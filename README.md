<!-- BEGIN_DOCS -->
<div align="center">

<a name="readme-top"></a>

**Loli CLI**

<img alt="pipelines" src="https://i.pinimg.com/originals/ce/26/14/ce2614ef4c70f04a2c578f972308f5b6.gif" width="250"/>

Hello Humans 👽! Loli is a pretty CLI that search animes passing images or links

[![Commitizen friendly](https://img.shields.io/badge/commitizen-friendly-brightgreen.svg)](https://www.conventionalcommits.org/en/v1.0.0/) [![Semantic Release](https://img.shields.io/badge/%20%20%F0%9F%93%A6%F0%9F%9A%80-semantic--release-e10079.svg)](https://semantic-release.gitbook.io/semantic-release/usage/configuration) [![Built with Devbox](https://jetpack.io/img/devbox/shield_galaxy.svg)](https://jetpack.io/devbox/docs/contributor-quickstart/)

</div>

# Overview

This project is a **CLI** that searches anime from images or links. It uses the [trace.moe](https://soruly.github.io/trace.moe-api/#/) API.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Install

Use Git and Go 1.25 or newer. Build the CLI from this repository to run the code you just downloaded.

```sh
git clone https://github.com/lpsm-dev/loli.git
cd loli
go build -o loli ./cmd/loli
./loli search --help
```

The help lists file and link searches without calling trace.moe. To install the executable in the Go binary directory, run `go install ./cmd/loli` and add that directory to `PATH`.

See the [contribution guide](CONTRIBUTING.md) to run the tests and prepare a pull request.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Usage

Search sends the image or URL to trace.moe. Use a public sample you have permission to share. Replace the example path or URL with your own. Matches depend on the scene and the service quota.

## Get anime with a file

```bash
./loli search file anime.jpg
```

## Get anime with a link

```bash
./loli search link https://example.org/scene.png
```

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Trace.moe

Example trace.moe response:

```json
{
  "frameCount": 745506,
  "error": "",
  "result": [
    {
      "anilist": {
        "id": 99939,
        "idMal": 34658,
        "title": {
          "native": "ネコぱらOVA",
          "romaji": "Nekopara OVA",
          "english": null
        },
        "synonyms": ["Neko Para OVA"],
        "isAdult": false
      },
      "filename": "Nekopara - OVA (BD 1280x720 x264 AAC).mp4",
      "episode": null,
      "from": 97.75,
      "to": 98.92,
      "similarity": 0.9440424588727485,
      "video": "https://media.trace.moe/video/99939/Nekopara%20-%20OVA%20(BD%201280x720%20x264%20AAC).mp4?t=98.33500000000001&token=xxxxxxxxxxxxxx",
      "image": "https://media.trace.moe/image/99939/Nekopara%20-%20OVA%20(BD%201280x720%20x264%20AAC).mp4?t=98.33500000000001&token=xxxxxxxxxxxxxx"
    }
  ]
}
```

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Demo

https://user-images.githubusercontent.com/58797390/192595643-a27003a5-d0ba-4abf-b8bb-19f449398190.mov

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Development

Install Task, Lefthook, Gitleaks, Go and actionlint. Run `task hooks` once per clone. Before the commit, `task staged` checks whitespace and secrets in the staged changes. Before the push, `task check` runs the project checks.

Also install Python 3 and yamllint. When migrating, keep a copy of custom hooks and disable the old `commit-msg` before running `task hooks`. Lefthook validates staged JSON and YAML files, the commit message, and the messages ahead of `origin/main` before the push. Update that reference with `git fetch origin main`.

# References

Relevant links for this documentation:

- https://soruly.github.io/trace.moe-api/#/
- https://img.olhardigital.com.br/wp-content/uploads/2021/07/Naruto-Classico-e-Naruto-Shippuden-fillers.jpg
- https://images.plurk.com/32B15UXxymfSMwKGTObY5e.jpg

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Versioning

See [**CHANGELOG.md**](CHANGELOG.md) for the change history.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Troubleshooting

If you hit a problem or want to contribute, open an [issue](https://github.com/lpsm-dev/loli/issues/new/choose).

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Show your support

<div align="center">

Star this project if it helped you.

<img alt="gif-footer" src="https://github.com/lpsm-dev/lpsm-dev/blob/0062b174ec9877e6dfc78817f314b4a0690f63ff/.github/assets/yoda.gif" width="225"/>

<br>
<br>

Inspired by [readme-md-generator](https://github.com/kefranabg/readme-md-generator)

</div>

<p align="right">(<a href="#readme-top">back to top</a>)</p>
<!-- END_DOCS -->
