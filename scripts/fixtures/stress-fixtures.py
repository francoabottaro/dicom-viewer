"""Create four synthetic 3000 x 3000 radiographs in a fresh test directory."""
import argparse
from pathlib import Path
import numpy as np
from pydicom import dcmread, dcmwrite
p = argparse.ArgumentParser()
p.add_argument("output", type=Path)
args = p.parse_args()
args.output.mkdir(parents=True, exist_ok=False)
y, x = np.ogrid[:3000, :3000]
for index in range(4):
    ds = dcmread(Path(__file__).resolve().parents[2]/"testdata"/"dicom"/"NATIVE16")
    ds.Rows = ds.Columns = 3000
    ds.PatientID = f"STRESS{index+1:06}"
    ds.PixelSpacing = [0.2, 0.2]
    ds.WindowCenter, ds.WindowWidth = 0, 4000
    ds.RescaleSlope, ds.RescaleIntercept = 1, 0
    ds.PhotometricInterpretation = "MONOCHROME2"
    ds.StudyInstanceUID = ds.StudyInstanceUID+"."+str(index+1)
    ds.SeriesInstanceUID = ds.SeriesInstanceUID+"."+str(index+1)
    ds.SOPInstanceUID = ds.SOPInstanceUID+"."+str(index+1)
    ds.file_meta.MediaStorageSOPInstanceUID = ds.SOPInstanceUID
    ds.InstanceNumber = index+1
    ds.SeriesDescription = "Patron sintetico"
    img = np.full((3000,3000), -1900, dtype=np.int16)
    r2 = (x-1500)**2+(y-1500)**2
    img[r2<1250**2] = 0
    img[(r2>1160**2)&(r2<1190**2)] = 1100
    for k in range(10):
        img[1730:2040,720+k*156:720+(k+1)*156] = -1800+k*400
    for k in range(4):
        band = 32 >> k
        img[840:1450,780+k*360:1050+k*360] = np.where(np.arange(270)//band%2, 1100,-1100)
    img[(x-1500-index*35)**2+(y-2260)**2<68**2] = 140
    # Distinct central markers let QA verify the identity of all four panes.
    img[1300:1700,1300:1700] = -1500 + index*700
    ds.PixelData = img.astype("<i2").tobytes()
    dcmwrite(args.output/f"IM{index+1:06}", ds, write_like_original=False)
