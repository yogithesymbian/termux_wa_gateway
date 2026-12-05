# Third-Party Notices

This is an initial inventory of selected modules referenced in `go.mod`.
The versions listed are declared in that file. Confirm the versions selected by
the build and which components are included in each distributed artifact.

| Module | Version in `go.mod` | License evidence |
| --- | --- | --- |
| `go.mau.fi/whatsmeow` | `v0.0.0-20261105212532-307a2edfd117` | The exact revision is unverified. The [upstream main branch license](https://github.com/tulir/whatsmeow/blob/main/LICENSE) is MPL-2.0. The [Go module proxy lookup](https://proxy.golang.org/go.mau.fi/whatsmeow/@v/v0.0.0-20261105212532-307a2edfd117.info) returned 404 during review. |
| `go.mau.fi/libsignal` | `v0.2.2` (indirect) | [Upstream v0.2.2 license text](https://raw.githubusercontent.com/tulir/libsignal-protocol-go/v0.2.2/LICENSE) is GNU GPL version 3. Inclusion in the Android ARM64 executable is unverified. |
| `google.golang.org/protobuf` | `v1.36.12` | [Upstream v1.36.12 license](https://raw.githubusercontent.com/protocolbuffers/protobuf-go/v1.36.12/LICENSE) is BSD-3-Clause. |
| `modernc.org/sqlite` | `v1.53.0` | [Upstream v1.53.0 license](https://raw.githubusercontent.com/modernc-org/sqlite/v1.53.0/LICENSE) is BSD-3-Clause. |

## Android binary distribution

Verify the exact source and license of the whatsmeow revision, the dependency
graph for Android ARM64, and the modules included in the release binary.
Collect the applicable copyright notices and license texts, including those
for distributed transitive components. Review [MPL 2.0 section 3.3](https://www.mozilla.org/en-US/MPL/2.0/)
for the exact components included. If GPLv3 applies to the combined binary,
provide its [Corresponding Source](https://www.gnu.org/licenses/gpl-3.0.html)
under the applicable distribution terms, with source access alongside the
binary download. This inventory covers the four modules listed above.
