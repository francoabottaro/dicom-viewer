"""Generate synthetic Part 10 fixtures and an independent pydicom display oracle.
Development only. Run with Debian bookworm python3-pydicom and python3-numpy.
"""
from pathlib import Path
import json
import struct
from pydicom import dcmread, dcmwrite
from pydicom.dataset import FileDataset, FileMetaDataset, Dataset
from pydicom.sequence import Sequence
from pydicom.uid import ExplicitVRLittleEndian, ImplicitVRLittleEndian
from pydicom.pixel_data_handlers.util import apply_modality_lut, apply_voi_lut

out = Path(__file__).resolve().parents[2] / "testdata" / "dicom"
out.mkdir(exist_ok=True)
base = "1.2.826.0.1.3680043.10.543.901"
cr = "1.2.840.10008.5.1.4.1.1.1"

def dataset(ts, sop, num):
    meta = FileMetaDataset()
    meta.TransferSyntaxUID = ts
    meta.MediaStorageSOPClassUID = sop
    meta.MediaStorageSOPInstanceUID = f"{base}.{num}"
    ds = FileDataset(None, {}, file_meta=meta, preamble=bytes(128))
    ds.is_little_endian = True
    ds.is_implicit_VR = ts == ImplicitVRLittleEndian
    ds.SOPClassUID, ds.SOPInstanceUID = sop, meta.MediaStorageSOPInstanceUID
    return ds

def image_case(name, ts, num, signed):
    ds = dataset(ts, cr, num)
    ds.PatientName = "SINTETICO"
    ds.PatientID = "PHANTOM"
    ds.StudyDate = "20000101"
    ds.StudyTime = "120000"
    ds.StudyID = "TEST"
    ds.Modality = "CR"
    ds.StudyInstanceUID, ds.SeriesInstanceUID = base+".20", base+".21"
    ds.SeriesNumber, ds.InstanceNumber = 1, num
    ds.Rows, ds.Columns, ds.SamplesPerPixel = 2, 4, 1
    ds.BitsAllocated = 16 if signed else 8
    ds.BitsStored = 12 if signed else 8
    ds.HighBit = ds.BitsStored - 1
    ds.PixelRepresentation = int(signed)
    ds.PhotometricInterpretation = "MONOCHROME1" if signed else "MONOCHROME2"
    ds.PixelSpacing = [0.6, 0.3]
    ds.PixelSpacingCalibrationType = "FIDUCIAL"
    ds.PatientOrientation = ["L","F"]
    vals = [-2048, -100, -1, 0, 1, 20, 99, 2047] if signed else [0, 1, 31, 65, 127, 128, 200, 255]
    ds.PixelData = struct.pack("<8h", *vals) if signed else bytes(vals)
    ds.RescaleSlope, ds.RescaleIntercept = 2, -10
    ds.WindowCenter, ds.WindowWidth = (0, 400) if signed else (220, 400)
    dcmwrite(out/name, ds, write_like_original=False)
    reread = dcmread(out/name)
    mod = apply_modality_lut(reread.pixel_array, reread)
    view = apply_voi_lut(mod, reread)
    lo = (-2048 if signed else 0)*2-10
    hi = (2047 if signed else 255)*2-10
    view = (view-lo)/(hi-lo)
    if signed:
        view = 1-view
    return {"samples": vals, "gray": [int(v*255+0.5) for v in view.flat]}

truth = {name:image_case(name,ts,n,s) for name,ts,n,s in
         [("NATIVE8", ImplicitVRLittleEndian,1,False),("NATIVE16",ExplicitVRLittleEndian,2,True)]}
(out/"expected.json").write_text(json.dumps(truth, indent=2)+"\n")
ds = dataset(ExplicitVRLittleEndian, "1.2.840.10008.1.3.10", 3)
records = []
for name in truth:
    record = Dataset()
    record.DirectoryRecordType = "IMAGE"
    record.RecordInUseFlag = 65535
    record.ReferencedFileID = name
    records.append(record)
ds.DirectoryRecordSequence = Sequence(records)
dcmwrite(out/"DICOMDIR", ds, write_like_original=False)

# A separate synthetic study checks the real SQ/US/OW decoding path.
from pydicom.tag import Tag
lutdir = out.parent / "lut"
lutdir.mkdir(exist_ok=True)
ds = dcmread(out/"NATIVE8")
ds.is_implicit_VR = False
ds.file_meta.TransferSyntaxUID = ExplicitVRLittleEndian
ds.SOPInstanceUID = ds.file_meta.MediaStorageSOPInstanceUID = base+".102"
del ds.RescaleSlope, ds.RescaleIntercept, ds.WindowCenter, ds.WindowWidth
def make_lut(values):
    item = Dataset()
    item.add_new(Tag(0x28,0x3002), "US", [len(values),0,8])
    item.add_new(Tag(0x28,0x3006), "US", values)
    return item
mod = make_lut([n//2 for n in range(256)])
mod.ModalityLUTType = "US"
ds.ModalityLUTSequence = Sequence([mod])
ds.VOILUTSequence = Sequence([make_lut([255-n for n in range(256)])])
dcmwrite(lutdir/"MODVOI", ds, write_like_original=False)
reread = dcmread(lutdir/"MODVOI")
rendered = apply_voi_lut(apply_modality_lut(reread.pixel_array,reread),reread)
(lutdir/"expected.json").write_text(json.dumps(rendered.flatten().tolist())+"\n")
from pydicom.uid import DeflatedExplicitVRLittleEndian
ds.file_meta.TransferSyntaxUID = DeflatedExplicitVRLittleEndian
dcmwrite(lutdir/"DEFLATED",ds,write_like_original=False)

# Test the difference between detector, unconfirmed and aspect-only geometry.
base_ds = dcmread(out/"NATIVE16")
del base_ds.PixelSpacingCalibrationType
base_ds.ImagerPixelSpacing = base_ds.PixelSpacing
base_ds.add_new(Tag(0x28,0x120), "SS", -2048)
base_ds.add_new(Tag(0x28,0x121), "SS", -100)
base_ds.PresentationLUTShape = "INVERSE"
dcmwrite(lutdir/"DETECTOR", base_ds, write_like_original=False)
del base_ds.PixelSpacing, base_ds.ImagerPixelSpacing, base_ds.PatientOrientation
base_ds.ImageOrientationPatient = [1, 0, 0, 0, 1, 0]
base_ds.PixelAspectRatio = [3, 2]
dcmwrite(lutdir/"ASPECT", base_ds, write_like_original=False)

# Native radiograph with an undefined-length sequence and item before Pixel Data.
# The two encodings have identical pixels, with the pixel header on either side of 4 KiB.
meta_cases = out.parent / "metadata"
meta_cases.mkdir(exist_ok=True)
sample = dcmread(out / "NATIVE16")
sample.Rows = sample.Columns = 64
sample.PixelData *= 512
code = Dataset()
code.CodeValue = "TEST"
code.CodingSchemeDesignator = "99TEST"
code.CodeMeaning = "Synthetic"
code.is_undefined_length_sequence_item = True
sample.ProcedureCodeSequence = Sequence([code])
sample["ProcedureCodeSequence"].is_undefined_length = True
for name, uid in (("short-header", 74), ("long-header", 75)):
    sample.SOPInstanceUID = sample.file_meta.MediaStorageSOPInstanceUID = f"{base}.{uid}"
    if name == "long-header":
        sample.add_new((0x0011, 0x0010), "LO", "SYNTHETIC")
        sample.add_new((0x0011, 0x1010), "OB", bytes(8192))
    dcmwrite(meta_cases / name, sample, write_like_original=False)
