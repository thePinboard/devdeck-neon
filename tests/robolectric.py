"""Reproduce the offline Android 8 to 17 tests after android/build.sh.
Uses a local test cache under android/build; initial download several hundred MB.
"""

from pathlib import Path
import hashlib, os, subprocess as sp, zipfile

base = Path(__file__).resolve().parents[1]
android = base / "android"
project = android / "build/robolectric"
sdk = Path(os.environ["ANDROID_HOME"])
work = project / "classes"
libs = project / "libraries"
device = project / "device"
for d in (project, work, libs, device, project / "gen"):
    (d).mkdir(exist_ok=True, parents=True)
def fetch(record):
    digest, rel = record.split()
    folder = device if "android-all-instrumented" in rel else libs
    dest = folder / Path(rel).name
    url = (
        "https://dl.google.com/dl/android/maven2/"
        if rel.startswith("androidx/")
        else "https://repo.maven.apache.org/maven2/"
    )
    if not dest.exists():
        sp.run(
            ["curl", "-fsSL", "--retry", "3", url + rel, "-o", str(dest)], check=True
        )
    with dest.open("rb") as f:
        if hashlib.file_digest(f, "sha256").hexdigest() != digest:
            raise ValueError("checksum: " + dest.name)
    if dest.suffix == ".aar":
        with zipfile.ZipFile(dest) as z:
            dest.with_suffix(".jar").write_bytes(z.read("classes.jar"))
from concurrent.futures import ThreadPoolExecutor
with ThreadPoolExecutor(5) as pool:
    list(pool.map(fetch,(base / "tests/maven-test.sha256").read_text().splitlines()))
api = Path(os.environ.get("DEV_SDK",sdk / "platforms/android-37.0/android.jar"))
if not api.exists():
    api = sdk / "platforms/android-37/android.jar"
aapt = str(Path(os.environ.get("DEV_TOOLS",sdk / "build-tools/37.0.0")) / "aapt2")


def run(*a):
    sp.run(list(map(str, a)), cwd=project, check=True)


import shutil

shutil.rmtree(project / "assets",ignore_errors=True)
shutil.copytree(base / "agent/ui", project / "assets", dirs_exist_ok=True)
run(aapt, "compile", "--dir", android / "res", "-o", project / "flat.zip")
run(
    aapt,
    "link",
    "-A",
    project / "assets",
    "--manifest",
    android / "AndroidManifest.xml",
    "-I",
    api,
    "--java",
    project / "gen",
    "-o",
    project / "resources.apk",
    project / "flat.zip",
)
config = work / "com/android/tools/test_config.properties"
config.parent.mkdir(exist_ok=True, parents=True)
config.write_text(
    f"android_merged_manifest={android}/AndroidManifest.xml\nandroid_merged_resources={android}/res\nandroid_resource_apk={project}/resources.apk\nandroid_custom_package=app.devdeck.mobile.neon\n"
)
appcp = os.pathsep.join(map(str,sorted((android / "build/deps").glob("*.jar"))))
run(
    "javac",
    "-source","8","-target",
    "8",
    "-encoding",
    "UTF-8",
    "-cp",
    str(api) + os.pathsep + appcp,
    "-d",
    work,
    *(android / "src").rglob("*.java"),
    *(project / "gen").rglob("*.java"),
)
cp = os.pathsep.join([str(work), appcp, os.pathsep.join(map(str,sorted(libs.glob("*.jar"))))])
run("javac", "-cp", cp, "-d", work, base / "tests/AndroidTest.java")
run(
    "java",
    "-Xmx1500m",
    "-Drobolectric.dependency.dir=" + str(device),
    "-Drobolectric.offline=true",
    "-cp",
    cp,
    "org.junit.runner.JUnitCore",
    "app.devdeck.mobile.AndroidTest",
)
