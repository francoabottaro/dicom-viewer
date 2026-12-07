#!/usr/bin/env python3
"""REQ-054: isolated Linux Go benchmark processes, no Fyne or patient data.

Build: go test -c -o /tmp/display.test ./internal/domain/viewport
Run: python3 scripts/bench/bench-display-resources.py /tmp/display.test --output result.json
"""
import argparse
import os
import platform
from common import measured, benchmark_record, write_report, positive
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--runs", type=int, default=3, choices=range(1, 11))
    parser.add_argument("--timeout", type=positive, default=120, help="seconds per benchmark process")
    args = parser.parse_args()
    if platform.system() != "Linux":
        parser.error("This harness reports Linux wait4 RSS units (KiB).")
    cases = {
        "gray4096": r"^BenchmarkDisplayRender/4096/Gray$",
        "rgba4096": r"^BenchmarkDisplayRender/4096/RGBA$",
        "four1024": r"^BenchmarkDisplayMultipleViews/4$",
        "series512": r"^BenchmarkDisplaySeries$",
    }
    results = []
    env = dict(os.environ, GOMAXPROCS="2")
    for name, pattern in cases.items():
        for run in range(args.runs):
            command = [str(args.binary.resolve()), "-test.run=^$",
                       f"-test.bench={pattern}", "-test.benchmem", "-test.benchtime=5x"]
            output, usage, elapsed = measured(command, env, args.timeout)
            metrics = benchmark_record(output, pattern.removeprefix('^').removesuffix('$'))
            results.append({"case": name, "run": run + 1,
                            "wall_seconds": elapsed,
                            "cpu_user_seconds": usage.ru_utime,
                            "cpu_system_seconds": usage.ru_stime,
                            "peak_rss_kib_linux": usage.ru_maxrss,
                            "command": command, "metrics": metrics, "benchmark": output})
    report = {"system": platform.platform(), "gomaxprocs": 2,
              "scope": "Go engine benchmark process; excludes Fyne/GPU. Synthetic native12-in16.",
              "results": results}
    write_report(args.output, report)


if __name__ == "__main__":
    main()
