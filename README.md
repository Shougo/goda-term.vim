# goda-term.vim

Terminals and shells in Vim and Neovim on
[goda.vim](https://github.com/Shougo/goda.vim): the successor of
[ddt.vim](https://github.com/Shougo/ddt.vim), with the configuration in Go
instead of TypeScript, and no Deno.

The UIs are in repositories of their own:

- [goda-term-ui-shell.vim](https://github.com/Shougo/goda-term-ui-shell.vim):
  a buffer with a prompt; each command line runs in a pseudo terminal, and
  its output (with its colors) is written in the buffer (ddt-ui-shell).
- [goda-term-ui-terminal.vim](https://github.com/Shougo/goda-term-ui-terminal.vim):
  a terminal job of Vim or Neovim (ddt-ui-terminal).

Before 1.0.0, a change that breaks extensions or configurations is made only
in a minor version and said in its release.

## Requirements

- Vim 9.1 or Neovim 0.11
- Go 1.26
- [goda.vim](https://github.com/Shougo/goda.vim)

## Usage

The configuration is a Go module that adds the UIs you use, in
`~/.vim/goda-term` (Neovim: `stdpath('config') .. '/goda-term'`); its
`main.go`:

```go
package main

import (
	"github.com/Shougo/goda-term-ui-shell.vim/ext/ui/shell"
	"github.com/Shougo/goda-term-ui-terminal.vim/ext/ui/terminal"
	"github.com/Shougo/goda-term.vim/term"
)

func main() {
	b := term.New()
	b.AddUI(shell.New(shell.Params{}))
	b.AddUI(terminal.New(terminal.Params{}))
	b.PatchGlobal(term.Options{
		UIParams: map[string]term.Params{
			"terminal": {"command": []string{"zsh"}},
		},
	})
	b.Main()
}
```

```sh
go mod init goda-term-config
go get github.com/Shougo/goda-term.vim@latest
go get github.com/Shougo/goda-term-ui-shell.vim@latest
go get github.com/Shougo/goda-term-ui-terminal.vim@latest
go mod tidy
```

(A whole one: [the author's](https://github.com/Shougo/shougo-s-github/tree/master/vim/rc/goda-term).)
It is built when goda-term starts first. To build it by hand, once
goda-term is loaded:

```vim
call goda#rebuild('term')
```

Then:

```vim
nnoremap [Space]t <Cmd>call goda_term#start(#{
      \   name: t:->get('goda_term_ui_terminal_last_name',
      \                 'terminal-' .. win_getid()),
      \   ui: 'terminal',
      \ })<CR>
```

The sources `term_tab` and `term_shell_history` of
[goda-fi.vim](https://github.com/Shougo/goda-fi.vim) are in `ext/fi`.

See `:help goda-term` for everything else, and `:help goda-term-ddt` for
the differences from ddt.vim.

## With goda-pm.vim

With [goda-pm.vim](https://github.com/Shougo/goda-pm.vim), the build uses
the plugins installed (`g:goda#workspace` of goda.vim): after an update,
it is built again, with no `go get -u`: by the installer of goda-pm-ext
(0.2.1 or later) at once if the plugin is loaded, or when it starts next
(its sources are newer). No `hook_post_update` is needed:

```toml
[[plugins]]
repo = 'Shougo/goda.vim'

[[plugins]]
repo = 'Shougo/goda-term.vim'
depends = 'goda.vim'
lazy = true

[[plugins]]
repo = 'Shougo/goda-term-ui-shell.vim'
depends = 'goda-term.vim'
lazy = true

[[plugins]]
repo = 'Shougo/goda-term-ui-terminal.vim'
depends = 'goda-term.vim'
lazy = true
```
