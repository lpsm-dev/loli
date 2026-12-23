<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Loli CLI

Loli searches anime from an image file or a public image URL. It uses the [trace.moe](https://soruly.github.io/trace.moe-api/#/) API.

<!-- START_TABLE_OF_CONTENTS -->

1\. [Loli CLI](#loli-cli)<br>
&nbsp;&nbsp;&nbsp;1\.1. [1. Install](#1-install)<br>
&nbsp;&nbsp;&nbsp;1\.2. [2. Search](#2-search)<br>
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;1\.2.1. [2.1. Search with a file](#21-search-with-a-file)<br>
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;1\.2.2. [2.2. Search with a link](#22-search-with-a-link)<br>
&nbsp;&nbsp;&nbsp;1\.3. [3. Example response](#3-example-response)<br>
&nbsp;&nbsp;&nbsp;1\.4. [4. Develop](#4-develop)<br>
&nbsp;&nbsp;&nbsp;1\.5. [5. Documents](#5-documents)<br>

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_TABLE_OF_CONTENTS -->

## 1. Install

Use Git and Go 1.25 or newer. Build the CLI from this repository to run the code you just downloaded.

```sh
git clone https://github.com/lpsm-dev/loli.git
cd loli
go build -o loli ./cmd/loli
./loli search --help
```

The help lists file and link searches without calling trace.moe. To install the executable in the Go binary directory, run `go install ./cmd/loli` and add that directory to `PATH`.

See the [contribution guide](CONTRIBUTING.md) to run the tests and prepare a pull request.

## 2. Search

Search sends the image or URL to trace.moe. Use a public sample you have permission to share. Replace the example path or URL with your own. Matches depend on the scene and the service quota.

### 2.1. Search with a file

```sh
./loli search file anime.jpg
```

### 2.2. Search with a link

```sh
./loli search link https://example.org/scene.png
```

## 3. Example response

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

A recorded demo is at [the usage video](https://user-images.githubusercontent.com/58797390/192595643-a27003a5-d0ba-4abf-b8bb-19f449398190.mov).

## 4. Develop

Install Task, Lefthook, Gitleaks, Go and actionlint. Run `task hooks` once per clone. Before the commit, `task staged` checks whitespace and secrets in the staged changes. Before the push, `task check` runs the project checks.

Also install Python 3 and yamllint. When migrating, keep a copy of custom hooks and disable the old `commit-msg` before running `task hooks`. Lefthook validates staged JSON and YAML files, the commit message, and the messages ahead of `origin/main` before the push. Update that reference with `git fetch origin main`.

## 5. Documents

- [trace.moe API](https://soruly.github.io/trace.moe-api/#/)
- [CHANGELOG.md](CHANGELOG.md)
- [Open an issue](https://github.com/lpsm-dev/loli/issues/new/choose)

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
