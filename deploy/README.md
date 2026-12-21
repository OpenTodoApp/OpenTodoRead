# Ways to install Read

One folder per platform, in the platform's own format. What people do with them is in [docs/install.md](../docs/install.md).
`make deploy` (part of `make check` and of CI) checks them all: the image, the variables (only ones the server reads),
port 8080, `/data`, and that each parses. CI also installs the `.deb` on a real machine, updates it and removes it.

`latest` is the newest release, so a template on it needs nothing after a release. Stores that offer an update only when
a version changes name the release; `make release-prepare VERSION=x.y.z` moves them all.

| Folder | Image | Where it goes | After a release |
| --- | --- | --- | --- |
| `systemd` | | The `.deb` and `.rpm` of each release | Nothing |
| `helm` | version | `oci://ghcr.io/opentodoapp/charts/opentodo-read`, by the release | Nothing |
| `unraid` | latest | [opentodo-unraid](https://github.com/OpenTodoApp/opentodo-unraid), by the release | Merge its pull request, if any |
| `runtipi` | version | [opentodo-runtipi](https://github.com/OpenTodoApp/opentodo-runtipi), by the release | Merge its pull request |
| `homeassistant` | version | [opentodo-homeassistant-addons](https://github.com/OpenTodoApp/opentodo-homeassistant-addons), by the release | Nothing |
| Homebrew, Scoop | version | [homebrew-tap](https://github.com/OpenTodoApp/homebrew-tap), [scoop-bucket](https://github.com/OpenTodoApp/scoop-bucket), made by `scripts/release/stores.sh` | Nothing |
| `coolify`, `podman`, `portainer`, `synology`, `fly`, `render` | latest | Used from here | Nothing |
| `railway` | latest | Typed into Railway's template composer | Nothing |
| `cosmos` | latest | A pull request to `azukaar/cosmos-servapps-official` | Nothing |
| `truenas` | version | Pasted by people | Nothing |
| `umbrel` | version | A pull request to `getumbrel/umbrel-apps` | A pull request |
| `casaos` | version | A pull request to `IceWhaleTech/CasaOS-AppStore` | A pull request |
| `dokploy` | version | A pull request to `Dokploy/templates` | A pull request |
| `easypanel` | version | A pull request to `easypanel-io/templates` | A pull request |
| `caprover` | version | A pull request to `caprover/one-click-apps` | A pull request |

None of the outside stores has Read yet.

## The project's own stores

The release's last job (`stores`) writes to the five repositories of ours. It needs, once, in **Settings → Environments →
release** of this repository, the secrets `PACKAGES_APP_ID` and `PACKAGES_APP_KEY` of the GitHub App that publishes
OpenTodo's packages, and that App installed on all five, with write access to contents and to pull requests.
Without the secrets it warns, and the release is whole all the same.

Where main takes only pull requests (`opentodo-runtipi` and `opentodo-unraid`), the job opens one, and merging it
publishes. A store that fails does not stop the others: re-run the job once it is fixed.

## Sending it to an outside store

Each takes a folder and wants the app tried on its platform first. OpenTodo's folders hold the exact steps, checkers and
texts of the same submissions: https://github.com/OpenTodoApp/OpenTodo/tree/main/deploy. What differs here:

- **Umbrel** wants the image pinned by digest (`docker buildx imagetools inspect ghcr.io/opentodoapp/opentodoread:x.y.z`),
  a `data/.gitkeep`, and the number of the pull request in `submission`.
- **CasaOS** wants the icon, a thumbnail (1176×663) and screenshots in its own repository, and their addresses in
  `x-casaos`.
- **Cosmos** wants a `description.json`, an icon and screenshots beside the compose file.
- **Easypanel** wants the logo and a screenshot in `assets/`.
- **Coolify** lists services from 1,000 GitHub stars.

Not here: a TrueNAS catalogue app, whose format is large and made with their tools, and Floo.
