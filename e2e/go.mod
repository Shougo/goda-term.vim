module github.com/Shougo/goda-term.vim/e2e

go 1.26.0

require (
	github.com/Shougo/goda-term-ui-terminal.vim v0.4.0
	github.com/Shougo/goda-term.vim v0.5.0
)

require github.com/Shougo/goda.vim v0.19.0 // indirect

// This goda-term.vim.
replace github.com/Shougo/goda-term.vim => ../
