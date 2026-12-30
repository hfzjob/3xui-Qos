#!/usr/bin/env python3
"""Apply the 3xuipro per-account QoS extension to the pinned Xray module."""
from pathlib import Path
import shutil
import sys

if len(sys.argv) != 2:
    raise SystemExit("usage: patch_xray_core.py /path/to/xray-core-module")

root = Path(sys.argv[1]).resolve()
default_go = root / "app/dispatcher/default.go"
qos_go = root / "app/dispatcher/qos.go"
source_qos = Path(__file__).resolve().parents[1] / "patches/xray/dispatcher/qos.go"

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
print(f"Applied 3xuipro per-account QoS patch to {root}")
