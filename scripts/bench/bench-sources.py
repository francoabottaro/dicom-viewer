#!/usr/bin/env python3
"""Linux: isolated source probes with wait4 CPU/RSS; synthetic inputs only."""
import argparse
import json
import os
from pathlib import Path
import tempfile
from common import measured, positive, write_report, source_record


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("test_binary", type=Path)
    parser.add_argument("archives", type=Path, nargs="+")
    parser.add_argument("--runs", type=int, default=3)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--scratch-parent", type=Path, help="target medium for temporary/cache/output files")
    parser.add_argument("--timeout", type=positive, default=120)
    args = parser.parse_args()
    if args.runs < 1:
        parser.error("--runs must be positive")
    results = []
    for archive in args.archives:
        for strategy in ("demand", "full"):
            for run in range(args.runs):
                env = dict(os.environ, DICOM_SOURCE_PROBE=str(archive.resolve()),
                           DICOM_SOURCE_STRATEGY=strategy, GOMAXPROCS="2")
                with tempfile.TemporaryDirectory(dir=args.scratch_parent) as scratch:
                    env["TMPDIR"] = scratch
                    command = [str(args.test_binary.resolve()), "-test.run=^TestSourceMetrics$", "-test.count=1"]
                    text, usage, elapsed = measured(command, env, args.timeout)
                metrics = source_record(text, strategy)
                metrics.update(Archive=archive.name, Run=run + 1,
                               WallSeconds=elapsed, PeakRSSKiB=usage.ru_maxrss,
                               UserCPUSeconds=usage.ru_utime, SystemCPUSeconds=usage.ru_stime)
                results.append(metrics)
                print(json.dumps(metrics), flush=True)
    write_report(args.output, results)


if __name__ == "__main__":
    main()
