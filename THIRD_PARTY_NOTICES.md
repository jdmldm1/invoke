# Third-Party Notices

Invoke's own source code is licensed under the [MIT License](LICENSE). It bundles or uses the
third-party components below, each under its own license. This file does not change the license of
Invoke's own code; follow the links for the exact terms.

## Bundled web libraries (`web/`)

| Component | Version | License | Source |
|---|---|---|---|
| [Monaco Editor](https://github.com/microsoft/monaco-editor) (`web/vs/`) | 0.40.0 | MIT | <https://github.com/microsoft/monaco-editor/blob/main/LICENSE.txt> |
| [xterm.js](https://github.com/xtermjs/xterm.js) | 5.3.0 | MIT | <https://github.com/xtermjs/xterm.js/blob/master/LICENSE> |
| [xterm-addon-fit](https://github.com/xtermjs/xterm.js/tree/master/addons/addon-fit) | 0.8.0 | MIT | <https://github.com/xtermjs/xterm.js/blob/master/LICENSE> |

## Go modules

| Module | License |
|---|---|
| [github.com/UserExistsError/conpty](https://github.com/UserExistsError/conpty) | MIT |
| [github.com/creack/pty](https://github.com/creack/pty) | MIT |
| [github.com/gorilla/websocket](https://github.com/gorilla/websocket) | BSD-2-Clause |
| [github.com/jchv/go-webview2](https://github.com/jchv/go-webview2) | MIT |
| [github.com/jchv/go-winloader](https://github.com/jchv/go-winloader) | ISC |
| [github.com/zserge/lorca](https://github.com/zserge/lorca) | MIT |
| [github.com/charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) and `charmbracelet/x`, `colorprofile` | MIT |
| [github.com/muesli/termenv](https://github.com/muesli/termenv), [lucasb-eyer/go-colorful](https://github.com/lucasb-eyer/go-colorful), [aymanbagabas/go-osc52](https://github.com/aymanbagabas/go-osc52), [xo/terminfo](https://github.com/xo/terminfo) | MIT |
| [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty), [mattn/go-runewidth](https://github.com/mattn/go-runewidth), [rivo/uniseg](https://github.com/rivo/uniseg), [clipperhouse/displaywidth](https://github.com/clipperhouse/displaywidth), [clipperhouse/uax29](https://github.com/clipperhouse/uax29) | MIT |
| [golang.org/x/sys](https://go.googlesource.com/sys), [golang.org/x/net](https://go.googlesource.com/net) | BSD-3-Clause |

## Used at run time, not bundled

| Component | License | Notes |
|---|---|---|
| [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) | Microsoft software license | Desktop window on Windows; installed with Windows |
| [Ollama](https://github.com/ollama/ollama) (`ollama/ollama` image) | MIT | Started in Docker for AI chat if you choose |
| [Inter](https://github.com/rsms/inter) font, via Google Fonts | SIL Open Font License 1.1 | Loaded by the browser and cast pages |
| [WiX Toolset](https://github.com/wixtoolset/wix) | MS-RL | Builds the installers only |
