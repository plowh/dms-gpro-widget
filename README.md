# GPro Wireless Battery

A bar widget for [dux shell](https://danklinux.com) (formerly DankMaterialShell) that shows the battery level of a Logitech G PRO Wireless mouse.

Made for my own setup (Logitech G PRO Wireless). It reads the device `mouse_hidpp_battery_0` and other mice aren't supported, though you're welcome to fork it.

## How it works

A small Go program reads the mouse's battery percentage from UPower and prints it. The widget (`plugin/MouseBattery.qml`) runs that program once a minute and displays the result in the bar.

## Requirements

- dux shell / DankMaterialShell
- [Go](https://go.dev/dl/) (to build the helper program)

## Install

```sh
git clone https://github.com/plowh/dms-gpro-widget
cd dms-gpro-widget

# build the helper program
go build -o ~/.local/bin/gpro-battery .

# link the plugin into the shell's plugins folder
mkdir -p ~/.config/DankMaterialShell/plugins
ln -sfn "$PWD/plugin" ~/.config/DankMaterialShell/plugins/logitechGPro
```

Then:

1. Open Settings → Plugins and click **Scan for Plugins**.
2. Enable **GPro Wireless Battery**.
3. Add it to your bar in the bar widget settings (make sure you add it to a bar that is enabled).
4. Run `dms restart`.

Test the helper on its own first if something looks wrong:

```sh
~/.local/bin/gpro-battery
```

It should print a percentage.

## Troubleshooting

- **The widget shows `--`:** run `~/.local/bin/gpro-battery` in a terminal. If it prints an error, fix that first (usually `upower` not seeing the mouse; check with `upower -e`).
- **Nothing shows in the bar:** check that the widget is added to a bar that is enabled, then run `dms restart`.
- **Reload the plugin after editing it:** `dms ipc call plugins reload logitechGPro`

## License

MIT