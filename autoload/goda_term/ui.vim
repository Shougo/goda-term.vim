" The UI API, as ddt#ui#*(). The session is that of the current buffer,
" unless {name} is given.

function! goda_term#ui#do_action(action, params = {}, name = get(b:, 'goda_term_name', '')) abort
  call s:close_completion()
  call goda_term#ui_action(a:name, a:action, a:params)
endfunction

" The popup of a completion in insert mode closes before an action: what
" the action writes later (the output of a command, from a callback) does
" not close it in Vim, where it stays until a key.
function! s:close_completion() abort
  if mode() !~# '^i'
    return
  endif
  if pumvisible()
    " No text replaced: the completion starts at the cursor.
    call complete(col('.'), [])
  endif
  if exists('*pum#visible') && pum#visible()
    call pum#close()
  endif
endfunction

function! goda_term#ui#get_input(name = get(b:, 'goda_term_name', '')) abort
  return goda_term#get_input(a:name)
endfunction

" Delete the current buffer forcibly, close the current tab, and go back to
" the window it was opened from (an editor started by $EDITOR in a session).
function! goda_term#ui#kill_editor() abort
  let tabpagenr = tabpagenr()
  let winid = s:editor_origin(tabpagenr)
  call goda_term#ui#buffer_delete(bufnr('%'))
  if tabpagenr('$') > 1
    execute 'tabclose' tabpagenr
  endif
  call win_gotoid(winid)
  if !has('nvim') && &l:buftype =~# 'terminal'
    " Vim redraws a terminal in Terminal-Job mode.
    silent! normal! A
  endif
endfunction

" The window the editor in the tab page {tabpagenr} was opened from: the
" current one of the tab page before ($EDITOR opens a tab page of its own,
" --remote-tab-wait-silent). Not the last UI: a command typed in a terminal
" (git commit) is no UI action, so that it may be of another tab page, and
" one of this tab page closes with it. Without a tab page before, the last
" UI, unless it is in this tab page (-1: none).
function! s:editor_origin(tabpagenr) abort
  let prev = tabpagenr('#')
  if prev > 0 && prev != a:tabpagenr
    return win_getid(tabpagewinnr(prev), prev)
  endif
  let winid = get(g:, 'goda_term_ui_last_winid', -1)
  return win_id2tabwin(winid)[0] == a:tabpagenr ? -1 : winid
endfunction

function! goda_term#ui#buffer_delete(bufnr) abort
  if a:bufnr < 0
    return
  endif
  let winid = get(win_findbuf(a:bufnr), 0, -1)
  if winid > 0
    let winid_save = win_getid()
    call win_gotoid(winid)
    " (enew!: the changes go with the buffer, also without 'hidden'.)
    silent enew!
    execute 'silent! bdelete!' a:bufnr
    call win_gotoid(winid_save)
  else
    execute 'silent! bdelete!' a:bufnr
  endif
endfunction

" The window of a UI: {params} (split, winWidth, ...).
function! goda_term#ui#_split(params) abort
  if a:params.split ==# ''
    return
  endif
  if a:params.split ==# 'floating' && exists('*nvim_open_win')
    call nvim_open_win(bufnr('%'), v:true, #{
          \   relative: 'editor',
          \   row: a:params.winRow,
          \   col: a:params.winCol,
          \   width: a:params.winWidth,
          \   height: a:params.winHeight,
          \   border: a:params.floatingBorder ==# '' ? 'none' : a:params.floatingBorder,
          \ })
  elseif a:params.split ==# 'vertical'
    vsplit
    execute 'vertical resize' a:params.winWidth
  elseif a:params.split ==# 'farleft'
    vsplit
    wincmd H
    execute 'vertical resize' a:params.winWidth
  elseif a:params.split ==# 'farright'
    vsplit
    wincmd L
    execute 'vertical resize' a:params.winWidth
  else
    split
    execute 'resize' a:params.winHeight
  endif
endfunction

" Move to the prompt before or after the cursor ({flags} of searchpos()).
function! goda_term#ui#_search_prompt(pattern, flags) abort
  call cursor(0, 1)
  let pattern = '^\%(' . a:pattern . '\m\).\?'
  let pos = searchpos(pattern, a:flags)
  if pos[0] == 0
    return
  endif
  call cursor(pos[0], matchend(getline(pos[0]), pattern))
endfunction

" The session {name} is gone (the binary was restarted): its buffers forget
" it.
function! goda_term#ui#_forget(name) abort
  for info in getbufinfo()
    if info.variables->get('goda_term_name', '') ==# a:name
      call setbufvar(info.bufnr, 'goda_term_name', '')
    endif
  endfor
  echomsg printf('goda-term: the session %s is gone: start it again',
        \ string(a:name))
endfunction

" Set the variables of the session {name} of the UI {ui} in the buffer
" {bufnr} (the current window).
function! goda_term#ui#_init_variables(name, ui, bufnr, cwd) abort
  call setbufvar(a:bufnr, 'goda_term_name', a:name)
  let t:goda_term_name = a:name
  let t:goda_term_ui_last_bufnr = a:bufnr
  let t:goda_term_ui_last_directory = a:cwd
  call settabvar(tabpagenr(), 'goda_term_ui_' . a:ui . '_last_name', a:name)
  let g:goda_term_ui_last_winid = win_getid()
endfunction


" After a UI action.
function! goda_term#ui#_acted() abort
  let g:goda_term_ui_last_winid = win_getid()
  redraw
endfunction

" Before a start: $EDITOR (and $GIT_EDITOR) for the jobs of the sessions,
" to edit in this Vim.
function! goda_term#ui#_set_editor(nvim_server) abort
  let editor = ''
  if exists('g:loaded_guise')
    " vim-guise sets $EDITOR itself.
  elseif v:progname ==# 'nvim' && executable('nvr') && v:servername !=# ''
    " neovim-remote (Neovim has no --remote-tab-wait-silent yet). The
    " editor starts in Normal mode: Insert mode of the session would go on
    " in it ("-cc": before the file, as "-c" waits for it to be closed).
    let editor = printf('nvr --servername=%s -cc stopinsert --remote-tab-wait-silent',
          \ v:servername)
  elseif executable(v:progpath) && has('clientserver') && v:servername !=# ''
    " (Vim leaves Insert mode itself: CTRL-\ CTRL-N first.)
    let editor = printf('%s --servername=%s --remote-tab-wait-silent',
          \ v:progpath, v:servername)
  elseif executable(v:progpath)
    let editor = v:progpath
  endif
  if editor !=# ''
    let $EDITOR = editor
    let $GIT_EDITOR = editor
  endif
endfunction
