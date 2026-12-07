"""MAINT-004: REQ-022/024/026/033/040/054 script regression checks."""
import importlib.util
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from unittest import mock

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT/'scripts/qa'))
sys.path.insert(0, str(ROOT/'scripts/bench'))
from frame import contains_phantom
from desktop import welcome_size
import desktop
import common

spec = importlib.util.spec_from_file_location('artifacts', ROOT/'scripts/build/artifacts.py')
artifacts = importlib.util.module_from_spec(spec)
spec.loader.exec_module(artifacts)
GRAY = json.loads((ROOT/'testdata/dicom/expected.json').read_text())['NATIVE8']['gray']


def phantom(x, y, cell_width, cell_height, values=GRAY):
    width, height = 960, 640
    rgb = bytearray(width*height*3)
    for row in range(2):
        for col in range(4):
            value = bytes([values[row*4+col]])*3
            for iy in range(y+row*cell_height,y+(row+1)*cell_height):
                start=(iy*width+x+col*cell_width)*3
                rgb[start:start+cell_width*3]=value*cell_width
    return rgb,width,height


class Pixels(unittest.TestCase):
    def test_main_viewport_and_wrong_level(self):
        self.assertTrue(contains_phantom(*phantom(343,143,112,224),GRAY))
        wrong=list(GRAY);wrong[4]=142
        self.assertFalse(contains_phantom(*phantom(343,143,112,224,wrong),GRAY))

    def test_sidebar_and_central_thumbnails_are_not_evidence(self):
        for x,y,cell_height in [(35,270,90),(400,250,45),(400,250,90)]:
            with self.subTest(x=x,y=y,h=cell_height):
                self.assertFalse(contains_phantom(*phantom(x,y,45,cell_height),GRAY))
        self.assertFalse(contains_phantom(bytearray(960*640*3),960,640,GRAY))

    def test_region_bounds(self):
        with self.assertRaises(ValueError):
            contains_phantom(*phantom(343,143,112,224),GRAY,(-1,0,500,500))


class Outputs(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.addCleanup(self.temp.cleanup)
        self.root=Path(self.temp.name)

    def build(self,target='linux-amd64'):
        p=self.root/target/'dicom-viewer';p.parent.mkdir();p.write_bytes(b'SYNTHETIC EXECUTABLE')
        artifacts.record(self.root,target)
        return p

    def test_empty_outputs_and_missing_explicit_target_fail(self):
        for action in ('audit','package','checksums'):
            result=subprocess.run([sys.executable,'-B',str(ROOT/'scripts/build/artifacts.py'),action,
                                   '--dist',str(self.root)],capture_output=True)
            self.assertNotEqual(result.returncode,0,action)
        self.build()
        with self.assertRaises(ValueError):
            artifacts.package(self.root,['linux-amd64','windows-386'])
        self.assertFalse((self.root/'packages/manifest.json').exists())

    def test_manifest_tracks_only_selected_build_and_rejects_changes(self):
        source=self.build()
        destination=self.root/'packages';destination.mkdir()
        stale=destination/'dicom-viewer-windows-386.exe';stale.write_bytes(b'OLD')
        artifacts.package(self.root,['linux-amd64'])
        artifacts.checksums(self.root,[])

        manifest=(self.root/'SHA256SUMS.txt').read_text()
        self.assertIn('linux-amd64/dicom-viewer',manifest)
        self.assertNotIn('windows-386',manifest)
        self.assertEqual(stale.read_bytes(),b'OLD')
        (destination/'dicom-viewer-linux-amd64').write_bytes(b'ALTERED')
        with self.assertRaises(ValueError):artifacts.checksums(self.root,[])
        self.assertEqual((self.root/'SHA256SUMS.txt').read_text(),manifest)
        source.write_bytes(b'NEW BUILD')
        with self.assertRaises(ValueError):artifacts.package(self.root,['linux-amd64'])

    def test_dist_option_can_precede_explicit_package_target(self):
        self.build()
        result = subprocess.run(
            ['bash', str(ROOT / 'scripts/build/package.sh'), '--dist', str(self.root), 'linux-amd64'],
            capture_output=True, text=True,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.root / 'packages/dicom-viewer-linux-amd64').is_file())

    def test_unrecorded_build_and_source_snapshot_mismatch_fail(self):
        self.build()
        with mock.patch.object(artifacts,'source_digest',return_value='different snapshot'):
            with self.assertRaises(ValueError):artifacts.package(self.root,['linux-amd64'])
        (self.root/'linux-amd64/build.json').unlink()
        with self.assertRaises(ValueError):artifacts.package(self.root,['linux-amd64'])

    def test_paths_cannot_escape_distribution_root(self):
        link=self.root/'linux-amd64';link.symlink_to('/tmp',target_is_directory=True)
        with self.assertRaises(ValueError):artifacts.binary(self.root,'linux-amd64')

    def test_clean_preserves_distribution_and_distclean_preserves_studies(self):
        scripts=self.root/'scripts/build';scripts.mkdir(parents=True)
        for name in ('clean.sh','distclean.sh'):shutil.copy2(ROOT/'scripts/build'/name,scripts/name)
        source=self.build()
        (self.root/'dist').mkdir()
        shutil.move(str(source.parent),self.root/'dist'/source.parent.name)
        source=self.root/'dist/linux-amd64/dicom-viewer'
        studies=source.parent/'studies';studies.mkdir();original=studies/'original';original.write_bytes(b'KEEP')
        coverage=self.root/'coverage.out';coverage.write_bytes(b'REGENERABLE')
        subprocess.run(['bash',str(scripts/'clean.sh')],check=True)
        self.assertTrue(source.exists());self.assertFalse(coverage.exists())
        subprocess.run(['bash',str(scripts/'distclean.sh')],check=True)
        self.assertFalse(source.exists());self.assertEqual(original.read_bytes(),b'KEEP')


class Benchmarks(unittest.TestCase):
    def measured_after_child_is_ready(self, command, pidfile, timeout):
        popen = subprocess.Popen

        def start_and_wait(*args, **kwargs):
            child = popen(*args, **kwargs)
            deadline = time.monotonic() + 10
            while child.poll() is None and time.monotonic() < deadline:
                if pidfile.exists() and pidfile.stat().st_size:
                    return child
                time.sleep(.01)
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            child.wait()
            self.fail("Child did not install its signal handler")

        with mock.patch.object(common.subprocess, "Popen", side_effect=start_and_wait):
            return common.measured(command, dict(os.environ), timeout)

    def test_metrics_require_the_expected_measured_benchmark(self):
        valid='BenchmarkDisplaySeries-2 5 12.5 ns/op 16 B/op 1 allocs/op\nPASS\n'
        self.assertEqual(common.benchmark_record(valid,'BenchmarkDisplaySeries')['iterations'],5)
        for invalid in ('PASS\n',valid.replace('Series','Other'),valid.replace(' 5 ',' 0 '),valid.replace('16 B/op','nan B/op')):
            with self.subTest(output=invalid),self.assertRaises(ValueError):
                common.benchmark_record(invalid,'BenchmarkDisplaySeries')

    def test_pass_only_binary_is_rejected_without_overwriting_report(self):
        with tempfile.TemporaryDirectory() as temp:
            root=Path(temp);binary=root/'fake';binary.write_text('#!/bin/sh\nprintf "PASS\\n"\n');binary.chmod(0o755)
            report=root/'evidence.json';report.write_text('PRIOR EVIDENCE')
            result=subprocess.run([sys.executable,'-B',str(ROOT/'scripts/bench/bench-display-resources.py'),
                                   str(binary),'--runs','1','--output',str(report)],capture_output=True)
            self.assertNotEqual(result.returncode,0)
            self.assertEqual(report.read_text(),'PRIOR EVIDENCE')

    @unittest.skipUnless(sys.platform=='linux','Linux wait4 measurements')
    def test_deadline_kills_and_reaps_an_unresponsive_child(self):
        with tempfile.TemporaryDirectory() as temp:
            pidfile=Path(temp)/'pid'
            code="import os,signal,time,pathlib; signal.signal(signal.SIGTERM,signal.SIG_IGN); pathlib.Path("+repr(str(pidfile))+").write_text(str(os.getpid())); time.sleep(60)"
            with self.assertRaises(TimeoutError):
                self.measured_after_child_is_ready([sys.executable, '-c', code], pidfile, .2)
            pid=int(pidfile.read_text())
            with self.assertRaises(ProcessLookupError):os.kill(pid,0)

    @unittest.skipUnless(sys.platform=='linux','Linux process groups')
    def test_timeout_retires_descendants_after_parent_exits(self):
        with tempfile.TemporaryDirectory() as directory:
            pidfile=Path(directory)/'descendant'
            code="""import os,signal,time,sys
if os.fork()==0:
 signal.signal(signal.SIGTERM,signal.SIG_IGN)
 open(sys.argv[1],'w').write(str(os.getpid()))
 while True: time.sleep(.1)
else:
 while True: time.sleep(.1)
"""
            pid=None
            try:
                with self.assertRaises(TimeoutError):
                    self.measured_after_child_is_ready([sys.executable, '-c', code, str(pidfile)], pidfile, .3)
                pid=int(pidfile.read_text())
                deadline=time.monotonic()+2
                while time.monotonic()<deadline:
                    status=Path(f'/proc/{pid}/stat')
                    try:
                        process_state = status.read_text().rsplit(')', 1)[1].split()[0]
                    except (FileNotFoundError, ProcessLookupError):
                        pid = None
                        break
                    if process_state == 'Z':
                        pid = None
                        break
                    time.sleep(.01)
                else:
                    self.fail('Owned descendant remained running after timeout')
            finally:
                if pid is not None:
                    try:os.kill(pid,signal.SIGKILL)
                    except ProcessLookupError:pass


class GUIContracts(unittest.TestCase):
    def test_current_and_legacy_launchers(self):
        self.assertTrue(welcome_size((800,600)))
        self.assertTrue(welcome_size((780,440)))
        self.assertFalse(welcome_size((960,640)))

    def test_window_selection_never_attaches_to_an_existing_viewer(self):
        process=mock.Mock(pid=os.getpid())
        process.poll.return_value=None
        original=desktop.wait_for
        short_wait=lambda check,*a,**k:original(check,seconds=.03,interval=.005)
        with mock.patch.object(desktop,'viewer_windows',return_value={'old'}),mock.patch.object(desktop,'wait_for',side_effect=short_wait):
            with self.assertRaises(TimeoutError):desktop.find_window(process,{'old'},wine=True)
        with mock.patch.object(desktop,'viewer_windows',return_value={'old','new'}),mock.patch.object(desktop,'run',return_value=str(os.getpid())):
            self.assertEqual(desktop.find_window(process,{'old'}),'new')


class FileSets(unittest.TestCase):
    def test_verification_remains_active_under_python_optimization(self):
        # Synthetic metadata adapter isolates validator control flow; the original
        # fixture bytes/hashes are real. End-to-end pydicom runs separately.
        for optimize in ([],['-O']):
            for case in ('valid','tree','hash','escape','duplicate','flag-vr','flag-value'):
                with self.subTest(optimize=optimize,case=case),tempfile.TemporaryDirectory() as temp:
                    folder=Path(temp)
                    for name in ('NATIVE8','NATIVE16'):shutil.copy2(ROOT/'testdata/dicom'/name,folder/name)
                    if case=='hash':(folder/'NATIVE8').write_bytes(b'CORRUPT')
                    program='''import sys,types,importlib.util,pathlib
root=pathlib.Path(sys.argv[1]);source=pathlib.Path(sys.argv[2]);case=sys.argv[3]
p=types.ModuleType('pydicom');f=types.ModuleType('pydicom.fileset')
flag=types.SimpleNamespace(VR='UL' if case=='flag-vr' else 'US',value=0 if case=='flag-value' else 0xffff)
def read(path):
 if pathlib.Path(path).name=='DICOMDIR':
  names=['PATIENT','STUDY','SERIES','IMAGE','IMAGE'] if case!='tree' else ['PATIENT']
  return types.SimpleNamespace(DirectoryRecordSequence=[types.SimpleNamespace(DirectoryRecordType=n,data_element=lambda key:flag) for n in names])
 return types.SimpleNamespace(SOPInstanceUID=pathlib.Path(path).name)
p.dcmread=read
instances=[types.SimpleNamespace(path=str(root/n),SOPInstanceUID=n) for n in ['NATIVE8','NATIVE16']]
if case=='escape':instances[0].path=str(source/'testdata/dicom/NATIVE8')
if case=='duplicate':instances[1].SOPInstanceUID='NATIVE8'
f.FileSet=lambda path:instances
sys.modules['pydicom']=p;sys.modules['pydicom.fileset']=f
spec=importlib.util.spec_from_file_location('check',source/'scripts/qa/check-fileset.py');module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
module.verify(root)
'''
                    result=subprocess.run([sys.executable,'-B',*optimize,'-c',program,str(folder),str(ROOT),case],capture_output=True)
                    self.assertEqual(result.returncode==0,case=='valid',result.stderr.decode())




class SourceMetricsTests(unittest.TestCase):
    def test_requires_complete_successful_nonempty_measurement(self):
        row = dict(Mode='demand', Files=2, **{k: 0 for k in (
            'FirstDecodedMS','IndexWithFirstDecodeMS','IndexOnlyMS',
            'NavigationMedianMS','ImportMS','ExportMS','TemporaryPeakBytes',
            'TemporaryFirstImageBytes')})
        text = 'SOURCE_METRICS '+json.dumps(row)+'\nPASS\n'
        self.assertEqual(common.source_record(text, 'demand'), row)
        for invalid in ('PASS\n', 'SOURCE_METRICS {}\nPASS\n',
                        text.replace('PASS', 'FAIL'), text.replace('"Files": 2', '"Files": 0'),
                        text.replace('"demand"', '"full"')):
            with self.assertRaises(ValueError):
                common.source_record(invalid, 'demand')


if __name__ == '__main__':
    unittest.main()
