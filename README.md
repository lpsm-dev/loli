<!-- BEGIN_DOCS -->
<div align="center">

<a name="readme-top"></a>

**Loli CLI**

<img alt="pipelines" src="https://i.pinimg.com/originals/ce/26/14/ce2614ef4c70f04a2c578f972308f5b6.gif" width="250"/>

Hello Humans 👽! Loli is a pretty CLI that search animes passing images or links

[![Commitizen friendly](https://img.shields.io/badge/commitizen-friendly-brightgreen.svg)](https://www.conventionalcommits.org/en/v1.0.0/) [![Semantic Release](https://img.shields.io/badge/%20%20%F0%9F%93%A6%F0%9F%9A%80-semantic--release-e10079.svg)](https://semantic-release.gitbook.io/semantic-release/usage/configuration) [![Built with Devbox](https://jetpack.io/img/devbox/shield_galaxy.svg)](https://jetpack.io/devbox/docs/contributor-quickstart/)

</div>

# Visão Geral

Este projeto é um **CLI** que busca animes a partir de imagens ou links. Ele utiliza a API do [trace.moe](https://soruly.github.io/trace.moe-api/#/) para realizar a busca.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Como Instalar?

Use Git e Go 1.25 ou mais recente. Compile o CLI a partir deste repositório para usar a versão do código que você acabou de baixar.

```sh
git clone https://github.com/lpsm-dev/loli.git
cd loli
go build -o loli ./cmd/loli
./loli search --help
```

A ajuda lista as buscas por arquivo e por link sem consultar o trace.moe. Para instalar o executável no diretório de binários do Go, execute `go install ./cmd/loli` e inclua esse diretório no `PATH`.

Consulte o [guia de contribuição](CONTRIBUTING.md) para rodar os testes e preparar um pull request.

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

# Desenvolvimento

Instale Task, Lefthook, Gitleaks, Go e actionlint. Execute `task hooks` uma vez por clone. Antes do commit, `task staged` verifica espaços em branco e segredos nas alterações preparadas. Antes do push, `task check` executa as verificações do projeto.

Instale também Python 3, yamllint e o CLI do Commitizen (`uv tool install commitizen==4.2.1`). Ao migrar, guarde uma cópia dos hooks personalizados e desative o antigo `commit-msg` antes de executar `task hooks`. O Lefthook valida arquivos JSON e YAML preparados para o commit, a mensagem do commit e as mensagens à frente de `origin/main` antes do push. Atualize a referência com `git fetch origin main`.

# Referências

Links relevantes para essa documentação:

- https://soruly.github.io/trace.moe-api/#/
- https://img.olhardigital.com.br/wp-content/uploads/2021/07/Naruto-Classico-e-Naruto-Shippuden-fillers.jpg
- https://images.plurk.com/32B15UXxymfSMwKGTObY5e.jpg

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Versionamento

Para verificar o histórico de mudanças, acesse o arquivo [**CHANGELOG.md**](CHANGELOG.md).

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Troubleshooting

Se você tiver algum problema ou queria contribuir, abra uma [issue](https://github.com/lpsm-dev/loli/issues/new/choose) nesse projeto.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

# Show your support

<div align="center">

Dê uma ⭐️ para este projeto se ele te ajudou!

<img alt="gif-footer" src="https://github.com/lpsm-dev/lpsm-dev/blob/0062b174ec9877e6dfc78817f314b4a0690f63ff/.github/assets/yoda.gif" width="225"/>

<br>
<br>

Feito com 💜 pelo **Time de DevOps** :wave: inspirado no [readme-md-generator](https://github.com/kefranabg/readme-md-generator)

</div>

<p align="right">(<a href="#readme-top">back to top</a>)</p>
<!-- END_DOCS -->
