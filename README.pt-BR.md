# toca

[English](README.md) | Português

Abre ou retoma uma sessão do tmux para um projeto.

O `toca` lista suas sessões abertas e seus projetos no `fzf`. Escolha um, e ele leva você para a sessão correspondente. Se ela ainda não existir, é criada com as janelas que você configurou.

Foi inspirado no [tmux-sessionizer](https://github.com/ThePrimeagen/tmux-sessionizer), do ThePrimeagen.

## Recursos

- Uma sessão por projeto, mesmo quando as pastas têm o mesmo nome.
- Projetos de vários diretórios, além das worktrees do git.
- Janelas iniciais por padrão, por linguagem ou por projeto.
- Preview do que a sessão mostra ou do estado do git no projeto.
- Criação de projetos, clonagem de repositórios e encerramento de sessões.
- Ordenação opcional por uso, com o `zoxide`.
- Funciona dentro e fora do tmux, e em um popup do tmux.
- Reconhece sessões restauradas pelo tmux-resurrect.

## Requisitos

- [Go](https://go.dev/dl/) 1.27 ou mais recente, só para compilar
- [tmux](https://github.com/tmux/tmux)
- [fzf](https://github.com/junegunn/fzf) 0.63 ou mais recente
- [git](https://git-scm.com), para worktrees, clonagem e preview
- [zoxide](https://github.com/ajeetdsouza/zoxide), opcional

## Instalação

### Com `go install`

```sh
go install github.com/paulosergioamorim/toca@latest
```

### A partir de um clone

```sh
git clone https://github.com/paulosergioamorim/toca
cd toca
go install .
```

As duas formas colocam o binário em `$(go env GOPATH)/bin`, normalmente `~/go/bin`, a menos que `GOBIN` esteja definido. Esse diretório precisa estar no `PATH`:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Só compilar

Para gerar o binário sem instalar, rode dentro do clone:

```sh
go build
```

Isso cria `./toca`, que você pode mover para qualquer diretório do `PATH`:

```sh
mkdir -p ~/.local/bin
mv toca ~/.local/bin/
```

## Integrações

Todas são opcionais.

### Autocomplete no zsh

Adicione ao `.zshrc`, depois do `compinit`:

```zsh
source <(toca --zsh)
```

Assim, `toca we<Tab>` completa com o caminho do projeto `web`, a partir de qualquer diretório.

### Popup do tmux

Para abrir o `toca` com `prefix f` em qualquer painel, adicione ao `tmux.conf`:

```tmux
bind f display-popup -E -w 80% -h 70% toca
```

O tmux precisa encontrar o `toca` no `PATH` dele. Se não encontrar, use o caminho completo do binário.

### Agentes de IA

A [skill](skills/toca/SKILL.md) ensina um agente a escrever sua configuração e a abrir, preparar ou inspecionar sessões. Para o Claude Code, rode dentro do clone:

```sh
mkdir -p ~/.claude/skills
cp -r skills/toca ~/.claude/skills/
```

Em outros agentes que leem `SKILL.md`, copie a pasta para o diretório de skills deles.

## Uso

| Comando | Ação |
| --- | --- |
| `toca` | Escolhe uma sessão aberta ou um projeto. |
| `toca <dir>` | Abre ou retoma a sessão de um diretório. |
| `toca <repo>` | Clona um repositório e o abre. Se já estiver clonado, só abre. |
| `toca -` | Volta para a sessão anterior. Fora do tmux, entra na mais recente. |
| `toca -d <dir>` | Cria a sessão sem exibi-la e imprime o ID dela. Também aceita `<repo>`. |
| `toca --check` | Valida a configuração. |
| `toca --check <dir>` | Mostra as janelas que uma sessão nova teria e de que parte da configuração elas vêm. |
| `toca --projects` | Imprime o nome e o diretório de cada projeto, separados por tab quando a saída não é um terminal. |
| `toca --zsh` | Imprime o autocomplete do zsh. |
| `toca --help` | Mostra a ajuda. |

`<repo>` pode ser `github.com/user/repo`, uma URL ou `git@host:user/repo`.

### Lista

As sessões abertas vêm primeiro, marcadas com `●`, seguidas dos projetos sem sessão.

| Tecla | Ação |
| --- | --- |
| `enter` | Abre a linha selecionada. Se nada corresponder ao texto, faz o mesmo que `ctrl-t`. |
| `ctrl-t` | Cria um projeto com o nome digitado, após confirmação, mesmo que outros nomes correspondam. |
| `ctrl-x` | Encerra a sessão selecionada, sem confirmação. A atual é protegida. |
| `esc` | Sai. |

As outras teclas são as do `fzf`, como `ctrl-n` e `ctrl-p` para mover a seleção.

As worktrees do git aparecem como `projeto/worktree`, cada uma com sua própria sessão.

### Nomes das sessões

A sessão recebe o nome da pasta. Se outro projeto já usar esse nome, a pasta acima entra na frente: `api` e `work_api`.

## Configuração

Opcional, em `~/.config/toca/config.toml`. Sem ela, o `toca` lista `~/programs` e abre sessões com uma única janela.

```toml
# diretórios que contêm projetos; ~/work/* procura dentro de cada diretório de ~/work
sources = ["~/programs", "~/work/*"]

# ordena os projetos por uso com o zoxide e conta os que são abertos pelo toca
zoxide = true

# janelas das sessões novas
windows = [
  { name = "editor", run = "nvim" },
  { name = "shell" },
]

# janelas dos projetos que contêm pelo menos um dos marcadores
[language.go]
markers = ["go.mod"]
windows = [
  { name = "editor", run = "nvim" },
  { name = "test", run = "go test ./..." },
]

# janelas de um único projeto
[project."~/programs/toca"]
windows = [
  { name = "editor", run = "nvim main.go" },
]
```

| Chave | Descrição | Padrão |
| --- | --- | --- |
| `sources` | Diretórios que contêm projetos. Começam com `/` ou `~/` e podem ser padrões, como `~/work/*`. | `["~/programs"]` |
| `zoxide` | Ordena os projetos por uso com o `zoxide`. | `false` |
| `windows` | Janelas das sessões novas. | uma com shell |
| `language.<nome>` | `markers` e `windows` de uma linguagem. O nome é livre, e os marcadores podem ser padrões, como `*.csproj`. | nenhum |
| `project."<dir>"` | `windows` de um projeto. | nenhum |

Projetos novos e clonados vão para o primeiro diretório de `sources` que não seja um padrão.

### Janelas

- `name` e `run` são opcionais. O comando em `run` é digitado no shell, então a janela continua aberta quando ele termina.
- A lista mais específica é usada por inteiro: a do projeto, depois a da linguagem, depois a padrão.
- `windows = []` abre uma única janela com shell.
- Um projeto que corresponde a várias linguagens recebe as janelas padrão e um aviso.
- As worktrees usam as janelas configuradas para o projeto delas.
- As janelas só são montadas quando a sessão é criada, não quando é retomada.

O `toca` nunca lê configuração de dentro de um projeto. Mesmo assim, comandos como `go test` ou `pnpm dev` executam código do projeto, então tenha cuidado ao abrir repositórios em que você não confia.

## Licença

[MIT](LICENSE)
