#!/usr/bin/env python3
"""REQ-024/026: explicit artifact inventory, verified builds and atomic publication."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
TARGETS = ('linux-386', 'linux-amd64', 'linux-arm64', 'windows-386',
           'windows-amd64', 'macos-amd64', 'macos-arm64')


def digest(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def source_digest(root=ROOT):
    result = hashlib.sha256()
    paths = [root / 'go.mod', root / 'go.sum', root / 'license.go', root / 'LICENSE']
    for directory in ('cmd', 'internal', 'assets'):
        paths.extend(p for p in (root / directory).rglob('*')
                     if p.is_file() and p.suffix != '.syso')
    for path in sorted(paths):
        result.update(path.relative_to(root).as_posix().encode() + b'\0')
        result.update(bytes.fromhex(digest(path)))
    return result.hexdigest()


def inside(root, path):
    if not path.resolve().is_relative_to(root.resolve()):
        raise ValueError(f'Artifact escapes output root: {path}')
    if '\n' in str(path) or '\r' in str(path):
        raise ValueError('Newlines are not supported in artifact paths')
    return path


def binary(root, target):
    if target.startswith('macos-'):
        folder = root / target / 'DICOM Viewer.app/Contents/MacOS'
        files = [p for p in folder.glob('*') if p.is_file()]
        if len(files) != 1:
            raise ValueError(f'{target}: expected exactly one bundle executable')
        return inside(root, files[0])
    return inside(root, root / target / ('dicom-viewer.exe' if target.startswith('windows-') else 'dicom-viewer'))


def atomic_text(path, content):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, name = tempfile.mkstemp(prefix='.publish-', dir=path.parent)
    temporary = Path(name)
    try:
        with os.fdopen(fd, 'w') as stream:
            stream.write(content)
        temporary.chmod(0o644)
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)


def inventory(root, target):
    exe = binary(root, target)
    if not exe.is_file():
        raise ValueError(f'Missing artifact: {exe}')
    folder = root / target / 'DICOM Viewer.app'
    files = sorted(p for p in folder.rglob('*') if p.is_file()) if target.startswith('macos-') else [exe]
    return {inside(root, p).relative_to(root).as_posix(): digest(p) for p in files}


def record(root, target):
    data = {'version': 1, 'target': target, 'source_sha256': source_digest(),
            'files': inventory(root, target)}
    atomic_text(root / target / 'build.json', json.dumps(data, indent=2) + '\n')


def verified(root, target):
    path = inside(root, root / target / 'build.json')
    if not path.is_file():
        raise ValueError(f'{target}: missing build.json; rebuild with scripts/build/build.sh or build.ps1')
    data = json.loads(path.read_text())
    if data.get('version') != 1 or data.get('target') != target or data.get('files') != inventory(root, target):
        raise ValueError(f'{target}: artifact changed since its build record')
    return data


def selected(root, targets):
    choices = targets or [t for t in TARGETS if (root / t).is_dir()]
    if not choices:
        raise ValueError('No artifacts found; specify and build at least one target')
    if len(set(choices)) != len(choices) or any(t not in TARGETS for t in choices):
        raise ValueError(f'Invalid/duplicate targets; allowed: {", ".join(TARGETS)}')
    return choices


def output_name(target):
    suffix = '.exe' if target.startswith('windows-') else '.zip' if target.startswith('macos-') else ''
    return f'dicom-viewer-{target}{suffix}'


def package(root, targets):
    builds = {target: verified(root, target) for target in targets}
    current = source_digest()
    if any(b['source_sha256'] != current for b in builds.values()):
        raise ValueError('Selected binaries do not match the current source snapshot; rebuild all selected targets')
    destination = inside(root, root / 'packages')
    destination.mkdir(exist_ok=True)
    # Stage every selected package before publishing the inventory. Extra old
    # packages are never silently included in the new manifest or checksums.
    with tempfile.TemporaryDirectory(prefix='.package-', dir=destination) as directory:
        stage = Path(directory)
        files = {}
        for target in targets:
            output = stage / output_name(target)
            if target.startswith('macos-'):
                subprocess.run(['ditto', '-c', '-k', '--keepParent', str(root / target / 'DICOM Viewer.app'), str(output)], check=True, timeout=120)
            else:
                shutil.copy2(binary(root, target), output)
            files['packages/' + output.name] = digest(output)
        # Invalidate any previous manifest before replacing its referenced files.
        (destination / 'manifest.json').unlink(missing_ok=True)
        (root / 'SHA256SUMS.txt').unlink(missing_ok=True)
        for name in files:
            os.replace(stage / Path(name).name, root / name)
        manifest = {'version': 1, 'source_sha256': current, 'builds': builds, 'files': files}
        atomic_text(destination / 'manifest.json', json.dumps(manifest, indent=2) + '\n')


def checksums(root, targets, include_examples=False):
    manifest = json.loads((root / 'packages/manifest.json').read_text())
    builds = manifest.get('builds', {})
    if manifest.get('version') != 1 or not builds or (targets and set(targets) != set(builds)):
        raise ValueError('Missing or incompatible package manifest')
    files = dict(manifest['files'])
    for target, recorded in builds.items():
        if target not in TARGETS or verified(root, target) != recorded:
            raise ValueError(f'{target}: packaged build no longer matches its source artifact')
        files.update(recorded['files'])
    if include_examples:
        import zipfile
        for target, filename, member in (
            ('linux-amd64', 'Visor-Linux-x64-fantoma.zip', 'DICOMViewer/DICOMViewer'),
            ('windows-386', 'Visor-Windows-x86-fantoma.zip', 'DICOMViewer/DICOMViewer.exe')):
            if target not in builds:
                raise ValueError(f'Example needs packaged target {target}')
            example = inside(root, root / 'examples' / filename)
            with zipfile.ZipFile(example) as archive, archive.open(member) as stream:
                if hashlib.file_digest(stream, 'sha256').hexdigest() != digest(binary(root, target)):
                    raise ValueError(f'{filename}: example contains a different viewer build')
            files[example.relative_to(root).as_posix()] = digest(example)
    for name, expected in files.items():
        if digest(inside(root, root / name)) != expected:
            raise ValueError(f'Artifact changed before checksumming: {name}')
    atomic_text(root / 'SHA256SUMS.txt', ''.join(f'{files[name]}  {name}\n' for name in sorted(files)))


def tool(*command):
    return subprocess.check_output(command, text=True, stderr=subprocess.STDOUT, timeout=30)


def audit(root, targets):
    for target in targets:
        verified(root, target)
        exe = binary(root, target)
        info = tool('go', 'version', '-m', str(exe))
        os_name, arch = target.split('-')
        os_name = 'darwin' if os_name == 'macos' else os_name
        if not re.search(r'\bGOOS=' + os_name + r'\s', info) or not re.search(r'\bGOARCH=' + arch + r'\s', info):
            raise ValueError(f'{target}: Go build identity does not match its target')
        print(tool('file', str(exe)).strip())
        if os_name == 'windows':
            imports = tool('objdump', '-p', str(exe))
            dlls = re.findall(r'DLL Name:\s*(\S+)', imports)
            allowed = {'gdi32', 'kernel32', 'msvcrt', 'opengl32', 'shell32', 'user32', 'advapi32', 'ole32', 'ws2_32', 'comdlg32'}
            if not dlls or any(d.lower().removesuffix('.dll') not in allowed for d in dlls):
                raise ValueError(f'{target}: missing/unexpected DLL imports: {dlls}')
            if 'Windows GUI' not in imports or '.rsrc' not in tool('objdump', '-h', str(exe)):
                raise ValueError(f'{target}: missing GUI subsystem or Windows resources')
            print('\n'.join(dlls))
        elif os_name == 'linux':
            print(tool('readelf', '-dW', str(exe)).strip())
            print(tool('readelf', '-VW', str(exe)).strip())
        else:
            print(tool('otool', '-L', str(exe)).strip())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('record-build', 'package', 'checksums', 'audit'))
    parser.add_argument('targets', nargs='*')
    parser.add_argument('--dist', type=Path, default=ROOT / 'dist')
    parser.add_argument('--include-examples', action='store_true')
    args = parser.parse_intermixed_args()
    root = args.dist.resolve()
    try:
        targets = selected(root, args.targets) if args.action != 'checksums' else args.targets
        if args.action == 'record-build':
            for target in targets:
                record(root, target)
        elif args.action == 'package':
            package(root, targets)
        elif args.action == 'audit':
            audit(root, targets)
        else:
            checksums(root, targets, args.include_examples)
    except (OSError, ValueError, KeyError, subprocess.SubprocessError) as error:
        parser.exit(1, f'{args.action}: {error}\n')


if __name__ == '__main__':
    main()
