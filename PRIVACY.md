# Privacy

Invoke is a terminal, editor and toolset that runs on your own machine. It has no account, telemetry,
analytics or advertising, and sends nothing to the developer.

## What stays on your machine

- Settings, terminal profiles, command history and the remote-access password hash, in
  `~/.invoke.json`, and window layouts in `~/.invoke_layouts.json`.
- Files you open or edit are read and written in place.

## What crosses the network

- **Server mode** serves the same UI over HTTP to other machines. Connections from localhost need no
  password; remote connections need the network access password you set. Anyone who signs in can run
  commands as the account Invoke runs under.
- **AI chat** sends the text you type, and any files you add as context, to the Ollama server set in
  Invoke's settings (`http://localhost:11434` by default). If you point it at another machine, that
  data goes there.
- **SSH and SCP** connect only to the hosts you enter.
- **Fonts**: the browser and cast pages load the Inter font from Google Fonts, which sends your IP
  address and browser details to Google under the
  [Google privacy policy](https://policies.google.com/privacy).

Nothing else is sent to third parties.
