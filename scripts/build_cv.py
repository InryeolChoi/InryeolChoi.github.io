"""Build the LaTeX CVs (Korean / English) into public/downloads.

Requires xelatex. Hangul uses Noto Serif CJK KR if installed, else AppleMyungjo (macOS).
Usage: python3 scripts/build_cv.py
Build files and logs are kept in cv/.build/ (git-ignored).
"""
import os
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CV_DIR = ROOT / "cv"
WORK_DIR = CV_DIR / ".build"
OUTPUT_DIR = ROOT / "public" / "downloads"
TARGETS = {
    "cv-ko.tex": "inryeol-choi-cv.pdf",
    "cv-en.tex": "inryeol-choi-cv-en.pdf",
}


def main() -> None:
    # MacTeX/BasicTeX install here; a new shell may not have it on PATH yet.
    os.environ["PATH"] = "/Library/TeX/texbin" + os.pathsep + os.environ.get("PATH", "")
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    WORK_DIR.mkdir(parents=True, exist_ok=True)
    for path in CV_DIR.glob("*.tex"):
        shutil.copy(path, WORK_DIR / path.name)

    failed = False
    for source, target in TARGETS.items():
        result = subprocess.run(
            ["xelatex", "-interaction=nonstopmode", "-halt-on-error", source],
            cwd=WORK_DIR,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        log = WORK_DIR / source.replace(".tex", ".log")
        if result.returncode != 0:
            failed = True
            print(f"FAILED {source} (full log: {log})")
            lines = log.read_text(errors="replace").splitlines() if log.exists() else []
            errors = [i for i, line in enumerate(lines) if line.startswith("!")]
            start = errors[0] if errors else max(len(lines) - 15, 0)
            print("\n".join(lines[start : start + 15]))
            continue
        shutil.copy(WORK_DIR / source.replace(".tex", ".pdf"), OUTPUT_DIR / target)
        print(f"built {OUTPUT_DIR / target}")

    if failed:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
