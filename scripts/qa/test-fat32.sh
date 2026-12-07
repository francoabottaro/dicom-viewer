#!/usr/bin/env bash
# Developer test. Mounts only a fresh image file in a disposable Linux runner.
set -euo pipefail
if [[ $# != 2 || $(id -u) != 0 ]]; then
  echo 'Uso en una VM Linux de pruebas: sudo bash scripts/qa/test-fat32.sh BINARIO_DE_TEST ZIP_DE_MUESTRA' >&2
  exit 2
fi
test_binary=$(realpath "$1")
sample=$(realpath "$2")
repo=$(cd "$(dirname "$0")/../.." && pwd)
user_id=${SUDO_UID:-1000}
group_id=${SUDO_GID:-1000}
[[ $user_id != 0 && -x $test_binary && -f $sample ]]
work=$(mktemp -d)
mount_dir=""
cleanup() {
  if [[ -n $mount_dir ]] && mountpoint -q "$mount_dir"; then
    umount "$mount_dir" || { echo "No se pudo desmontar $mount_dir" >&2; return 1; }
  fi
  rm -rf -- "$work"
}
trap cleanup EXIT
chmod 711 "$work"
image="$work/volumen.img"
truncate -s 128M "$image"
mkfs.fat -F 32 -n ESTUDIOSTST "$image"
mount_media() {
  mount_dir="$work/$1"
  mkdir "$mount_dir"
  mount -t vfat -o "loop,$2,uid=$user_id,gid=$group_id,umask=022,utf8=1" "$image" "$mount_dir"
  export DICOM_TEST_FAT_VOLUME="$mount_dir"
}
as_user() { setpriv --reuid="$user_id" --regid="$group_id" --clear-groups "$@"; }
mount_media 'USB Ñ' rw
as_user unzip -q "$sample" -d "$mount_dir"
as_user mkdir "$mount_dir/temporales"
cd "$repo/internal/infra/transfer"
as_user env TMPDIR=/tmp DICOM_TEST_TRANSFER_ROOT="$mount_dir/temporales" DICOM_TEST_FAT_MODE=rw "$test_binary" -test.v -test.count=1 \
  -test.run '^(TestExportImport|TestSelectionFileSet|TestPartialConflictCancelAndRemove|TestSourceDisappears|TestSourceReplacement|TestFATFileLimit)$'
available=$(df -kP "$mount_dir" | awk 'END {print $4}')
(( available > 1024 ))
as_user dd if=/dev/zero of="$mount_dir/FILLER.TMP" bs=1024 count="$((available-1024))" status=none
as_user env TMPDIR=/tmp DICOM_TEST_FAT_MODE=low "$test_binary" -test.v -test.count=1 -test.run '^TestFATSpaceDuringCopy$'
as_user rm "$mount_dir/FILLER.TMP"
umount "$mount_dir"
mount_media 'Otra unidad Ñ' ro
as_user env TMPDIR=/tmp DICOM_TEST_FAT_MODE=ro "$test_binary" -test.v -test.count=1 -test.run '^TestFATReadOnlyStudy$'
cmp "$mount_dir/DICOMViewer/studies/DICOM/IM000001" "$repo/testdata/dicom/NATIVE8"
umount "$mount_dir"
fsck.fat -n "$image"
