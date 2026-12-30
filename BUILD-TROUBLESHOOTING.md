# Build troubleshooting

## Xray QoS patch fails with PermissionError on default.go

Symptom:

```text
PermissionError: [Errno 13] Permission denied: '.build/xray-core/app/dispatcher/default.go'
```

Cause: `go mod download` extracts Go module source into the module cache with
read-only permissions. The workflow used `cp -a`, which correctly preserved
those permissions in `.build/xray-core`; the QoS patcher then could not edit
`app/dispatcher/default.go` or create `qos.go`.

Fix in this source package:

- The Linux workflow runs `chmod -R u+rwX .build/xray-core` immediately after
  copying the module cache into the temporary build directory.
- `scripts/patch_xray_core.py` also makes its target directories and files
  owner-writable before applying the patch, making the patcher robust when
  invoked outside GitHub Actions as well.

This resolves the reported permission error. It does not by itself prove the
remaining Go/Xray compilation or runtime QoS behavior; those must be verified
by a successful GitHub Actions run and a test VPS.
