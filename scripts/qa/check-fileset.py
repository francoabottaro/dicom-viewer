#!/usr/bin/env python3
"""REQ-033/040: independent checks; validation also runs with Python -O."""
import argparse
from hashlib import sha256
from pathlib import Path


def verify(root):
    from pydicom import dcmread
    from pydicom.fileset import FileSet
    source = Path(__file__).resolve().parents[2] / 'testdata/dicom'
    expected = {str(dcmread(source / n).SOPInstanceUID): sha256((source / n).read_bytes()).digest()
                for n in ('NATIVE8', 'NATIVE16')}
    root = root.resolve()
    index = dcmread(root / 'DICOMDIR')
    if [str(r.DirectoryRecordType) for r in index.DirectoryRecordSequence] != ['PATIENT', 'STUDY', 'SERIES', 'IMAGE', 'IMAGE']:
        raise ValueError('Unexpected DICOMDIR record tree')
    for record in index.DirectoryRecordSequence:
        flag = record.data_element('RecordInUseFlag')
        if flag is None or flag.VR != 'US' or flag.value != 0xFFFF:
            raise ValueError('Invalid DICOMDIR RecordInUseFlag')
    instances = list(FileSet(root / 'DICOMDIR'))
    if len(instances) != len(expected):
        raise ValueError('Wrong instance count')
    for inst in instances:
        path = Path(inst.path).resolve()
        if not path.is_relative_to(root):
            raise ValueError('Instance escapes File-set root')
        uid = str(inst.SOPInstanceUID)
        if uid not in expected or sha256(path.read_bytes()).digest() != expected.pop(uid):
            raise ValueError('Unexpected/duplicate instance or original SHA-256 mismatch')
    if expected:
        raise ValueError('Missing originals')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('root', type=Path)
    args = parser.parse_args()
    try:
        verify(args.root)
    except (OSError, ValueError) as error:
        parser.exit(1, f'File-set verification failed: {error}\n')
    print('pydicom verified directory tree, instance UIDs, relative references and both original SHA-256 hashes')


if __name__ == '__main__':
    main()
