"""REQ-019/022: measure only after independently verifying four synthetic views."""
from pathlib import Path
import os
import time
from desktop import click, geometry, key, run, search, wait_for
from frame import read_rgb


def oracles(folder):
    import pydicom
    values = []
    for index in range(1, 5):
        ds = pydicom.dcmread(folder / f'IM{index:06}')
        if (str(ds.PatientID) != f'STRESS{index:06}' or (ds.Rows, ds.Columns) != (3000, 3000)
                or float(ds.WindowCenter) != 0 or float(ds.WindowWidth) != 4000):
            raise ValueError('Regenerate the four identity-marked images with scripts/fixtures/stress-fixtures.py')
        sample = int(ds.pixel_array[1500, 1500])
        if sample != -1500 + (index - 1) * 700:
            raise ValueError('Synthetic central identity marker does not match')
        # DICOM LINEAR, C0/W4000, original samples and independent scalar oracle.
        values.append(round((sample + 2000) / 3999 * 255))
    return values


def centers(size):
    width, height = size
    if size != (960, 640):
        raise ValueError('Stress profile requires a fresh 960x640 scale-1 desktop')
    left, right, top, bottom = 271, width - 90, 143, height - 45
    return [(round(left + (right-left)*x), round(top + (bottom-top)*y))
            for y in (.25, .75) for x in (.25, .75)]


def marker(rgb, width, x, y, value):
    return all(rgb[(j*width+i)*3:(j*width+i)*3+3] == bytes([value])*3
               for j in range(y-3, y+4) for i in range(x-3, x+4))


def select_four(window, process, values, shot):
    key(window, '4')
    points = centers(geometry(window))
    for index, (x, y) in enumerate(points):
        click(window, x, y)
        search(window, f'STRESS{index+1:06}')
        last_click = 0
        def loaded():
            nonlocal last_click
            run('import', '-window', window, shot)
            rgb, width, _ = read_rgb(shot)
            if marker(rgb, width, x, y, values[index]):
                return True
            if time.monotonic() - last_click >= .5:
                click(window, 130, 210)
                last_click = time.monotonic()
            return False
        wait_for(loaded, process, f'identity of pane {index+1}', interval=.1)
    verify_four(window, values, shot)


def verify_four(window, values, shot):
    run('import', '-window', window, shot)
    rgb, width, height = read_rgb(shot)
    if not all(marker(rgb, width, x, y, v) for (x, y), v in zip(centers((width, height)), values)):
        raise ValueError('Four-pane pixel identities are not present; refusing memory evidence')


def sample(pid, stage, cycle, start):
    proc = Path(f'/proc/{pid}')
    status = dict(line.split(':', 1) for line in (proc/'status').read_text().splitlines())
    groups = dict(graphics=0, binary=0, anon=0, other=0)
    executable = str((proc/'exe').resolve())
    category = 'other'
    for line in (proc/'smaps').read_text().splitlines():
        if line and line[0] in '0123456789abcdef' and '-' in line.split()[0]:
            parts = line.split(None, 5)
            path = parts[5] if len(parts) > 5 else ''
            category = ('graphics' if any(t in path for t in ['libLLVM','libGL','libEGL','libgallium','/dri/','swrast'])
                        else 'binary' if path.removesuffix(' (deleted)') == executable
                        else 'anon' if not path or path.startswith('[') else 'other')
        elif line.startswith('Pss:'):
            groups[category] += int(line.split()[1])
    print(f'stage={stage} cycle={cycle} seconds={time.monotonic()-start:.3f} '
          f'rss_KiB={status["VmRSS"].split()[0]} peak_KiB={status["VmHWM"].split()[0]} '
          f'pss_KiB={sum(groups.values())} ' + ' '.join(f'{k}_pss_KiB={v}' for k,v in groups.items()), flush=True)


def ticks(pid):
    fields = Path(f'/proc/{pid}/stat').read_text().rsplit(')',1)[1].split()
    return int(fields[11]) + int(fields[12])


def stress(window, process, fixtures, scratch):
    cycles = int(os.environ.get('DICOM_STRESS_CYCLES', '100'))
    if cycles <= 0:
        raise ValueError('DICOM_STRESS_CYCLES must be positive')
    values = oracles(fixtures)
    shot = scratch / 'verified.png'
    start = time.monotonic()
    # A visible window can precede initial indexing/layout and event handlers.
    # Wait for the first decoded image before issuing layout/search commands.
    def initial_image():
        run('import', '-window', window, shot)
        rgb, width, height = read_rgb(shot)
        points = centers((width, height))
        x = round((points[0][0] + points[1][0]) / 2)
        y = round((points[0][1] + points[2][1]) / 2)
        return marker(rgb, width, x, y, values[0])
    wait_for(initial_image, process, 'initial stress image', seconds=45)
    select_four(window, process, values, shot)
    sample(process.pid, 'ready', 0, start)
    output = os.environ.get('DICOM_STRESS_FRAMEBUFFER')
    if output:
        run('import', '-window', window, str(Path(output).with_name(Path(output).stem+'-inicio.png')))
    for cycle in range(1, cycles+1):
        key(window, 'i', 'z', 'r', '2', '4', 'Left', 'Right')
        select_four(window, process, values, shot)
        if cycle % 10 == 0:
            sample(process.pid, 'active', cycle, start)
    time.sleep(3)
    verify_four(window, values, shot)
    sample(process.pid, 'idle', cycles, start)
    before = ticks(process.pid)
    time.sleep(3)
    print(f'idle_ticks_over_3s={ticks(process.pid)-before}', flush=True)
    if output:
        run('import', '-window', window, output)
    # Optional kernel diagnostics are identified as group-wide, not process RSS.
    for line in Path(f'/proc/{process.pid}/cgroup').read_text().splitlines():
        if line.startswith('0::'):
            cgroup = (Path('/sys/fs/cgroup') / line[3:].lstrip('/')).resolve()
            if cgroup.is_relative_to('/sys/fs/cgroup'):
                for name in ('cpu.max','memory.max','memory.peak','memory.events'):
                    path = cgroup/name
                    if path.is_file():
                        print(f'cgroup_scope={cgroup} {name}\n{path.read_text().strip()}')
