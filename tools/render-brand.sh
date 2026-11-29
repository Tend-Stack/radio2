#!/usr/bin/env bash
# Regenerates every PNG and SVG in internal/site/assets/brand/.
#
# Needs: bash, Chrome for Testing (set CHROME), ffmpeg. No Node.
# Text assets (lockups, badges, banners) are drawn as small HTML pages and
# rendered by Chrome at a high device scale factor, then cropped and
# downscaled with ffmpeg (Chrome will not write images under ~256 px).
# Text is set in Noto Sans Bold (falling back to system-ui), so render on a
# machine that has Noto Sans; the PNGs are committed, CI does not render.
#
#   tools/render-brand.sh            # everything
#   CHROME=/path/to/chrome tools/render-brand.sh
set -euo pipefail

CHROME="${CHROME:-/mnt/nas-main/MyApps/Projects/Tendcast/tools/chrome-for-testing-158/x/chrome-linux64/chrome}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/internal/site/assets/brand"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/r2brand.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT

# Palette
ORANGE=#c4471a; ORANGE_DK=#f08a5d; PAPER=#fbfaf7; INK=#1d1c1a; MUTED=#5d5a54; NIGHT=#131211
FONT="'Noto Sans', system-ui, -apple-system, 'Segoe UI', Roboto, Arial, sans-serif"

mkdir -p "$OUT"/{mark,lockups,badges,banners}

# The mark, exactly as in assets/icon.svg. $1 = stroke colour.
# $2 $3 = wave opacities (default .65 .35); $4 = outer wave width (default 4).
# One-colour marks pass "1 1 3.5": solid strokes, hierarchy by width alone.
# Dark-background marks pass ".9 .72" so the waves do not turn muddy.
mark_paths() {
  local o1=${2:-.65} o2=${3:-.35} w3=${4:-4} a1 a2
  [ "$o1" = 1 ] || a1=" opacity=\"$o1\""
  [ "$o2" = 1 ] || a2=" opacity=\"$o2\""
  cat <<P
<g fill="none" stroke="$1" stroke-linecap="round" stroke-linejoin="round"><path d="M22 30a10 10 0 1 1 18 6L22 54h22" stroke-width="7"/><path d="M17.3 21.5A17 17 0 0 1 46.7 21.5" stroke-width="4.5"${a1:-}/><path d="M11.2 18A24 24 0 0 1 52.8 18" stroke-width="$w3"${a2:-}/></g>
P
}
# Inline mark for HTML: $1 colour, $2 css size (px), $3 $4 $5 as mark_paths
mark_html() {
  echo "<svg width=\"$2\" height=\"$2\" viewBox=\"0 0 64 64\" style=\"display:block;flex:none\">$(mark_paths "$1" "${3:-}" "${4:-}" "${5:-}")</svg>"
}
svg_file() { # $1 file, $2 inner markup
  printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">\n%s\n</svg>\n' "$2" > "$1"
}

# render NAME CSSW CSSH DSF  (HTML on stdin) -> $WORK/NAME.png at CSSW*DSF x CSSH*DSF
render() {
  local name=$1 w=$2 h=$3 dsf=$4
  local winw=$(( w > 800 ? w : 800 )) winh=$(( h > 700 ? h : 700 ))
  { echo "<!doctype html><meta charset=utf-8><style>html,body{margin:0;padding:0;background:transparent}body{font-family:$FONT;font-weight:700;-webkit-font-smoothing:antialiased}</style><body>"; cat; } > "$WORK/$name.html"
  timeout 60 "$CHROME" --headless=new --no-sandbox --disable-gpu --user-data-dir="$WORK/profile" \
    --hide-scrollbars --force-device-scale-factor="$dsf" --default-background-color=00000000 \
    --window-size="$winw,$winh" --screenshot="$WORK/$name.full.png" "file://$WORK/$name.html" >/dev/null 2>&1
  ffmpeg -v error -y -i "$WORK/$name.full.png" -vf "crop=$((w*dsf)):$((h*dsf)):0:0,format=rgba" "$WORK/$name.png"
}
# scale NAME OUTFILE W H [opaque]
scale() {
  local fmt=rgba; [ "${5:-}" = opaque ] && fmt=rgb24
  ffmpeg -v error -y -i "$WORK/$1.png" -vf "scale=$3:$4:flags=lanczos,format=$fmt" "$2"
}

# ---- 1. The mark ---------------------------------------------------------
svg_file "$OUT/mark/radio2-mark-color.svg"      "$(mark_paths $ORANGE)"
svg_file "$OUT/mark/radio2-mark-color-dark.svg" "$(mark_paths $ORANGE_DK .9 .72)"
svg_file "$OUT/mark/radio2-mark-black.svg"      "$(mark_paths '#000000' 1 1 3.5)"
svg_file "$OUT/mark/radio2-mark-white.svg"      "$(mark_paths '#ffffff' 1 1 3.5)"
svg_file "$OUT/mark/radio2-app-icon.svg" "<rect width=\"64\" height=\"64\" fill=\"$PAPER\"/><g transform=\"translate(32 32) scale(.72) translate(-32 -31)\">$(mark_paths $ORANGE)</g>"
for v in color:$ORANGE color-dark:$ORANGE_DK black:'#000000' white:'#ffffff'; do
  n=${v%%:*}; c=${v#*:}
  case $n in color-dark) x=".9 .72 4";; black|white) x="1 1 3.5";; *) x="";; esac
  { echo "<div style=\"width:512px;height:512px\">"; mark_html "$c" 512 $x; echo "</div>"; } | render "mark-$n" 512 512 1
  for s in 64 128 256 512; do scale "mark-$n" "$OUT/mark/radio2-mark-$n-$s.png" $s $s; done
done
echo "<div style=\"width:512px;height:512px;background:$PAPER;display:flex;align-items:center;justify-content:center\">$(mark_html $ORANGE 372)</div>" | render tile 512 512 1
for s in 64 128 256 512; do scale tile "$OUT/mark/radio2-app-icon-$s.png" $s $s opaque; done

# ---- 2. Lockups (PNG only: the wordmark is live text) -------------------
lockup() { # $1 name $2 layout $3 mark colour $4 text colour $5 file key $6 wave args
  if [ "$2" = h ]; then
    cat <<H | render "$1" 360 100 4
<div style="width:360px;height:100px;display:flex;align-items:center;gap:14px;padding-left:2px">$(mark_html "$3" 88 ${6:-})<span style="font-size:50px;letter-spacing:-.02em;color:$4;line-height:1;white-space:nowrap">Radio 2.0</span></div>
H
    scale "$1" "$OUT/lockups/radio2-lockup-$5.png" 360 100
    scale "$1" "$OUT/lockups/radio2-lockup-$5@2x.png" 720 200
  else
    cat <<H | render "$1" 240 240 4
<div style="width:240px;height:240px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px">$(mark_html "$3" 128 ${6:-})<span style="font-size:46px;letter-spacing:-.02em;color:$4;line-height:1;white-space:nowrap">Radio 2.0</span></div>
H
    scale "$1" "$OUT/lockups/radio2-lockup-$5.png" 240 240
    scale "$1" "$OUT/lockups/radio2-lockup-$5@2x.png" 480 480
  fi
}
lockup lk-h-light h $ORANGE    $INK    horizontal-light
lockup lk-h-dark  h $ORANGE_DK '#f4f2ee' horizontal-dark '.9 .72 4'
lockup lk-s-light s $ORANGE    $INK    stacked-light
lockup lk-s-dark  s $ORANGE_DK '#f4f2ee' stacked-dark '.9 .72 4'

# ---- 3. Badges (PNG only, 1x and 2x) -------------------------------------
badge() { # $1 family(station|works) $2 style $3 size(160|240)
  local label main="Radio 2.0" bg border fg mk fgl mx=""
  case $1 in station) label="";; works) label="Works with";; esac
  case $2 in
    light)  bg=$PAPER;  border=$INK;     fg=$INK;       fgl=$MUTED;   mk=$ORANGE;;
    dark)   bg=$NIGHT;  border='#4a4744'; fg='#f4f2ee'; fgl='#b9b4ac'; mk=$ORANGE_DK; mx='.9 .72 4';;
    orange) bg=$ORANGE; border=$ORANGE;  fg='#ffffff';  fgl='#ffffff'; mk='#ffffff'; mx='1 1 3.5';;
  esac
  local W H R MK LS MS PAD GAP LB
  if [ "$3" = 240 ]; then W=240 H=72 R=14 MK=54 LS=12 MS=27 PAD=15 GAP=11 LB=3
  else W=160 H=48 R=10 MK=36 LS=9 MS=18 PAD=10 GAP=8 LB=2; fi
  # The station badge has no label line: mark and name only, centred.
  local labelhtml="<span style=\"font-size:${LS}px;font-weight:600;color:$fgl;line-height:1;letter-spacing:.01em\">$label</span>" jc=flex-start
  if [ "$1" = station ]; then
    labelhtml=""; jc=center
    if [ "$3" = 240 ]; then MK=52 MS=32 PAD=14; else MK=34 MS=21 PAD=10; fi
  fi
  cat <<H | render "b-$1-$2-$3" $W $H 8
<div style="box-sizing:border-box;width:${W}px;height:${H}px;border-radius:${R}px;background:$bg;border:1px solid $border;display:flex;align-items:center;justify-content:$jc;gap:${GAP}px;padding:0 ${PAD}px 0 ${PAD}px">
$(mark_html "$mk" $MK $mx)
<div style="display:flex;flex-direction:column;justify-content:center;gap:${LB}px;white-space:nowrap">$labelhtml<span style="font-size:${MS}px;color:$fg;line-height:1;letter-spacing:-.02em">$main</span></div>
</div>
H
  scale "b-$1-$2-$3" "$OUT/badges/radio2-badge-$1-$2-$3.png" $W $H
  scale "b-$1-$2-$3" "$OUT/badges/radio2-badge-$1-$2-$3@2x.png" $((W*2)) $((H*2))
}
for f in station works; do for s in light dark orange; do for z in 160 240; do badge $f $s $z; done; done; done

# ---- 4. Banners and social ----------------------------------------------
# banner NAME W H OUTFILE  (HTML body on stdin, laid out in a W x H box)
banner() {
  { echo "<div style=\"box-sizing:border-box;width:${2}px;height:${3}px;overflow:hidden;position:relative;background:$PAPER;color:$INK\">"; cat; echo "</div>"; } | render "$1" "$2" "$3" 1
  scale "$1" "$OUT/banners/$4" "$2" "$3" opaque
}
# Decorative faded mark in a corner
ghost() { echo "<div style=\"position:absolute;$1;opacity:.07\">$(mark_html $ORANGE $2)</div>"; }

banner og 1200 630 radio2-og-1200x630.png <<H
$(ghost "right:-120px;bottom:-140px" 640)
<div style="position:absolute;left:110px;top:150px;display:flex;align-items:center;gap:56px">$(mark_html $ORANGE 190)<span style="font-size:112px;letter-spacing:-.025em;line-height:1">Radio 2.0</span></div>
<p style="position:absolute;left:110px;top:400px;margin:0;font-size:36px;font-weight:500;color:$MUTED;line-height:1.35;width:900px">An open standard for internet radio.</p>
<p style="position:absolute;left:110px;top:520px;margin:0;font-size:28px;color:$ORANGE">radio2.org</p>
H

banner og-template 1200 630 radio2-og-template-1200x630.png <<H
<div style="position:absolute;left:0;top:0;width:1200px;height:14px;background:$ORANGE"></div>
<div style="position:absolute;left:80px;top:70px;display:flex;align-items:center;gap:22px">$(mark_html $ORANGE 96)<span style="font-size:46px;letter-spacing:-.02em">Now on Radio 2.0</span></div>
<div style="position:absolute;left:80px;top:220px;width:1040px;height:300px;border-radius:28px;background:#fff;border:2px solid #e6e2da"></div>
<p style="position:absolute;left:80px;top:548px;margin:0;font-size:24px;font-weight:600;color:$MUTED">Your station name and logo go in the white panel.</p>
<p style="position:absolute;right:80px;top:548px;margin:0;font-size:24px;color:$ORANGE">radio2.org</p>
H

banner b728 728 90 radio2-banner-728x90.png <<H
<div style="position:absolute;left:0;top:0;bottom:0;width:6px;background:$ORANGE"></div>
<div style="position:absolute;left:28px;top:0;height:90px;display:flex;align-items:center;gap:16px">$(mark_html $ORANGE 58)<div><div style="font-size:26px;letter-spacing:-.02em;line-height:1.1">Now on Radio 2.0</div><div style="font-size:15px;font-weight:600;color:$MUTED;margin-top:4px">One open file says who we are and what is playing.</div></div></div>
<div style="position:absolute;right:22px;top:25px;height:40px;padding:0 18px;border-radius:20px;background:$ORANGE;color:#fff;font-size:16px;line-height:40px">radio2.org</div>
H

banner b300 300 250 radio2-banner-300x250.png <<H
<div style="position:absolute;left:0;top:0;right:0;height:6px;background:$ORANGE"></div>
<div style="position:absolute;left:0;right:0;top:22px;display:flex;flex-direction:column;align-items:center;gap:10px">$(mark_html $ORANGE 84)<div style="font-size:28px;letter-spacing:-.02em">Radio 2.0</div><div style="font-size:14px;font-weight:600;color:$MUTED">An open standard for internet radio</div></div>
<div style="position:absolute;left:50%;bottom:18px;transform:translateX(-50%);height:36px;padding:0 20px;border-radius:18px;background:$ORANGE;color:#fff;font-size:15px;line-height:36px;white-space:nowrap">radio2.org</div>
H

banner b160 160 600 radio2-banner-160x600.png <<H
<div style="position:absolute;left:0;top:0;right:0;height:6px;background:$ORANGE"></div>
$(ghost "left:-60px;bottom:-40px" 300)
<div style="position:absolute;left:0;right:0;top:70px;display:flex;flex-direction:column;align-items:center;gap:20px">$(mark_html $ORANGE 100)<div style="font-size:30px;letter-spacing:-.02em;line-height:1">Radio 2.0</div><div style="width:124px;text-align:center;font-size:15px;font-weight:600;color:$MUTED;line-height:1.35">An open standard for internet radio</div></div>
<div style="position:absolute;left:50%;top:420px;transform:translateX(-50%);height:36px;padding:0 18px;border-radius:18px;background:$ORANGE;color:#fff;font-size:14px;line-height:36px">radio2.org</div>
H

banner social 1500 500 radio2-social-header-1500x500.png <<H
$(ghost "right:40px;top:-60px" 620)
<div style="position:absolute;left:150px;top:0;height:500px;display:flex;align-items:center;gap:48px">$(mark_html $ORANGE 170)<div><div style="font-size:100px;letter-spacing:-.025em;line-height:1">Radio 2.0</div><div style="font-size:34px;font-weight:500;color:$MUTED;margin-top:14px">An open standard for internet radio</div></div></div>
<div style="position:absolute;left:0;right:0;bottom:0;height:12px;background:$ORANGE"></div>
H

banner avatar 400 400 radio2-avatar-400x400.png <<H
<div style="position:absolute;inset:0;display:flex;align-items:center;justify-content:center">$(mark_html $ORANGE 290)</div>
H

banner story 1080 1920 radio2-story-1080x1920.png <<H
$(ghost "right:-200px;top:-120px" 900)
<div style="position:absolute;left:0;right:0;top:520px;display:flex;flex-direction:column;align-items:center;gap:56px">$(mark_html $ORANGE 360)<div style="font-size:120px;letter-spacing:-.025em;line-height:1">Radio 2.0</div><div style="font-size:48px;font-weight:500;color:$MUTED;text-align:center;line-height:1.3;width:760px">We are on Radio 2.0, the open standard for internet radio.</div></div>
<div style="position:absolute;left:0;right:0;bottom:200px;text-align:center;font-size:44px;color:$ORANGE">radio2.org</div>
<div style="position:absolute;left:0;right:0;bottom:0;height:24px;background:$ORANGE"></div>
H

echo "brand assets written to $OUT"
