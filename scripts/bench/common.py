"""Bounded Linux child measurements and validation shared by benchmark harnesses."""
import json
import math
import os
from pathlib import Path
import re
import signal
import subprocess
import tempfile
import time


def positive(value):
    number = float(value)
    if not math.isfinite(number) or number <= 0:
        raise ValueError('Expected a finite positive number')
    return number


def measured(command, env, timeout):
    """wait4 metrics with a deadline, group termination and unconditional reaping."""
    positive(timeout)
    if not hasattr(os, 'wait4'):
        raise RuntimeError('Linux wait4 is required for CPU/RSS measurements')
    with tempfile.TemporaryFile() as log:
        child = subprocess.Popen(command, env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
        start = time.monotonic()
        try:
            while True:
                pid, status, usage = os.wait4(child.pid, os.WNOHANG)
                if pid:
                    child.returncode = os.waitstatus_to_exitcode(status)
                    break
                if time.monotonic() - start > timeout:
                    raise TimeoutError(f'Process exceeded {timeout}s: {command[0]}')
                time.sleep(.01)
        finally:
            if child.returncode is None:
                try:
                    os.killpg(child.pid, signal.SIGTERM)
                except ProcessLookupError:
                    pass
                deadline = time.monotonic() + 1
                while time.monotonic() < deadline:
                    pid, status, _ = os.wait4(child.pid, os.WNOHANG)
                    if pid:
                        child.returncode = os.waitstatus_to_exitcode(status)
                        break
                    time.sleep(.01)
            # A reaped parent does not imply an empty process group. Always
            # retire descendants, including those ignoring TERM, before returning.
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            if child.returncode is None:
                _, status, _ = os.wait4(child.pid, 0)
                child.returncode = os.waitstatus_to_exitcode(status)
        log.seek(0)
        text = log.read().decode('utf-8', errors='replace')
        if child.returncode:
            raise RuntimeError(f'Child exited {child.returncode}: {text}')
        return text, usage, time.monotonic() - start


def benchmark_record(text, expected):
    """PASS alone, a skipped benchmark or a different benchmark is not evidence."""
    if not re.search(r'^PASS\s*$', text, re.M):
        raise ValueError('Missing Go PASS result')
    rows = re.findall(r'^(Benchmark\S+)\s+(\d+)\s+([\d.eE+\-]+)\s+ns/op\s+(.+)$', text, re.M)
    matches = []
    for name, iterations, ns, extra in rows:
        logical = re.sub(r'-\d+$', '', name)
        if logical != expected:
            continue
        memory = re.search(r'([\d.eE+\-]+)\s+B/op\s+([\d.eE+\-]+)\s+allocs/op', extra)
        if int(iterations) <= 0 or not math.isfinite(float(ns)) or float(ns) < 0 or memory is None:
            raise ValueError('Invalid/empty benchmark metrics')
        values = list(map(float, memory.groups()))
        if any(not math.isfinite(v) or v < 0 for v in values):
            raise ValueError('Invalid memory metrics')
        matches.append({'name': name, 'iterations': int(iterations), 'ns_op': float(ns),
                        'bytes_op': values[0], 'allocs_op': values[1]})
    if len(matches) != 1:
        raise ValueError(f'Expected exactly one measured {expected}; got {len(matches)}')
    return matches[0]


def write_report(path, report):
    """Publish a complete report atomically; preserve prior evidence on failure."""
    path = Path(path)
    fd, name = tempfile.mkstemp(prefix='.report-', dir=path.parent)
    try:
        with os.fdopen(fd, 'w') as stream:
            json.dump(report, stream, indent=2, allow_nan=False)
            stream.write('\n')
        os.replace(name, path)
    finally:
        Path(name).unlink(missing_ok=True)


def source_record(text, strategy):
    rows = [json.loads(line.removeprefix('SOURCE_METRICS '))
            for line in text.splitlines() if line.startswith('SOURCE_METRICS ')]
    if len(rows) != 1 or not re.search(r'^PASS\s*$', text, re.M):
        raise ValueError('Expected one successful SOURCE_METRICS result')
    row = rows[0]
    if not isinstance(row, dict) or row.get('Mode') != strategy:
        raise ValueError('Source strategy does not match requested measurement')
    fields = ('FirstDecodedMS', 'IndexWithFirstDecodeMS', 'IndexOnlyMS',
              'NavigationMedianMS', 'ImportMS', 'ExportMS',
              'TemporaryPeakBytes', 'TemporaryFirstImageBytes')
    if not isinstance(row.get('Files'), int) or isinstance(row['Files'], bool) or row['Files'] < 1:
        raise ValueError('Source measurement must decode a nonempty corpus')
    if any(not isinstance(row.get(k), (int, float)) or isinstance(row[k], bool)
           or not math.isfinite(row[k]) or row[k] < 0 for k in fields):
        raise ValueError('Missing or invalid source metrics')
    return row
