#!/usr/bin/env bash
# Records a demo tape as a GIF, from the repository root:
#
#   demo/record.sh demo/dashboard.tape img/gitport_ssh_demo.gif
#
# VHS encodes GIFs in one ffmpeg pass that keeps every frame in memory until
# the palette is known, which takes several gigabytes for a long, large
# recording. The tapes therefore only write their frames (their Output is a
# directory), and this script encodes them in two streaming passes: one to
# build the palette, one to apply it. The filters are the ones VHS uses, so
# the result looks the same.
set -euo pipefail

tape=$1
gif=$2

setting() {
	sed -n "s/^Set $1 //p" "$tape" | tail -1
}

frames=$(sed -n 's/^Output "\(.*\/\)"$/\1/p' "$tape")
if [ -z "$frames" ]; then
	echo "$tape must Output to a frames directory (a path ending in /)" >&2
	exit 1
fi
width=$(setting Width)
height=$(setting Height)
rate=$(setting Framerate)
rate=${rate:-50}
padding=60
background="#171717"

rm -rf "$frames"
vhs "$tape"

filters="[0][1]overlay,
	scale=$((width - 2 * padding)):$((height - 2 * padding)):force_original_aspect_ratio=1,
	fps=$rate,
	pad=$width:$height:(ow-iw)/2:(oh-ih)/2:$background,
	fillborders=left=$padding:right=$padding:top=$padding:bottom=$padding:mode=fixed:color=$background"
inputs=(
	-r "$rate" -start_number 1 -i "$frames/frame-text-%05d.png"
	-r "$rate" -start_number 1 -i "$frames/frame-cursor-%05d.png"
)

palette="$frames/palette.png"
ffmpeg -v error -y "${inputs[@]}" \
	-filter_complex "$filters,palettegen=max_colors=256" "$palette"
ffmpeg -v error -y "${inputs[@]}" -i "$palette" \
	-filter_complex "$filters[video];[video][2]paletteuse" "$gif"

rm -rf "$frames"
echo "Wrote $gif"
