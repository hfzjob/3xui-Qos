#!/usr/bin/env python3
"""Apply the 3xui-Qos per-account QoS extension to the pinned Xray module."""
from pathlib import Path
import shutil
import stat
import sys

if len(sys.argv) != 2:
    raise SystemExit("usage: patch_xray_core.py /path/to/xray-core-module")

root = Path(sys.argv[1]).resolve()
default_go = root / "app/dispatcher/default.go"
qos_go = root / "app/dispatcher/qos.go"
source_qos = Path(__file__).resolve().parents[1] / "patches/xray/dispatcher/qos.go"

# Go's module download cache marks extracted source files and directories
# read-only. The release workflow copies that tree with `cp -a`, which
# preserves those permissions. Make only the paths this patch writes to
# owner-writable before editing/creating files.
for directory in (root, root / "app", root / "app/dispatcher"):
    if directory.is_dir():
        mode = directory.stat().st_mode
        directory.chmod(mode | stat.S_IRUSR | stat.S_IWUSR | stat.S_IXUSR)
if default_go.is_file():
    mode = default_go.stat().st_mode
    default_go.chmod(mode | stat.S_IRUSR | stat.S_IWUSR)
if qos_go.exists():
    mode = qos_go.stat().st_mode
    qos_go.chmod(mode | stat.S_IRUSR | stat.S_IWUSR)

if not default_go.is_file() or not source_qos.is_file():
    raise SystemExit("Xray source layout mismatch: app/dispatcher/default.go or QoS patch missing")

text = default_go.read_text(encoding="utf-8")
if "applyQoSToDispatchLinks(ctx, user, inboundLink, outboundLink)" not in text:
    marker = "\treturn inboundLink, outboundLink\n}"
    if text.count(marker) != 1:
        raise SystemExit("Could not uniquely locate DefaultDispatcher.getLink() insertion point")
    text = text.replace(marker,
        "\tapplyQoSToDispatchLinks(ctx, user, inboundLink, outboundLink)\n" + marker, 1)

if "applyQoSToDirectLink(ctx, user, link)" not in text:
    start = text.find("func WrapLink(")
    if start < 0:
        raise SystemExit("Could not locate WrapLink()")
    end = text.find("\n}", start)
    if end < 0:
        raise SystemExit("Could not locate end of WrapLink()")
    section = text[start:end]
    marker = "\treturn link"
    if section.count(marker) != 1:
        raise SystemExit("Could not uniquely locate WrapLink() return")
    section = section.replace(marker,
        "\tapplyQoSToDirectLink(ctx, user, link)\n" + marker, 1)
    text = text[:start] + section + text[end:]

# Verify the patch still targets the expected dispatcher API and do not silently
# compile an unsupported source tree.
if "func (d *DefaultDispatcher) getLink(ctx context.Context)" not in text:
    raise SystemExit("Unexpected Xray dispatcher API: getLink signature changed")
if "func WrapLink(ctx context.Context, policyManager policy.Manager, statsManager stats.Manager, link *transport.Link)" not in text:
    raise SystemExit("Unexpected Xray dispatcher API: WrapLink signature changed")

default_go.write_text(text, encoding="utf-8")
shutil.copyfile(source_qos, qos_go)
print(f"Applied 3xui-Qos per-account QoS patch to {root}")
