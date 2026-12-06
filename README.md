# Pind

Program your keyboard and mouse on Linux with Lua.

```sh
pind run [-c script.lua]
```

Default script: `~/.config/pind/main.lua`.

Requires read access to `/dev/input/event*` and write access to `/dev/uinput`.

## Build

```sh
go mod tidy
make build
```

## Lua API

```lua
pind.on(event, callback)

pind.keyboard.down(key)
pind.keyboard.up(key)
pind.keyboard.press(key)

pind.mouse.move(dx, dy)
pind.mouse.down(button)
pind.mouse.up(button)
pind.mouse.click(button)

pind.devices.keyboards()
pind.devices.mice()
```

### Hooks

Use `pind.on(event, callback)` to listen for events. The callback receives the event arguments.

```lua
pind.on("key_down", function(code, name, device)
    print(name, device)
end)

pind.on("mouse_down", function(code, name, device)
    print("Clicked:", name)
end)

pind.on("device_added", function(name, path, kind)
    print("Connected:", name, kind)
end)
```

Multiple callbacks can be registered for the same event.

### Events

| Event | Arguments |
|---|---|
| `key_down`, `key_up`, `key_repeat` | `code, name, device` |
| `mouse_down`, `mouse_up` | `code, name, device` |
| `mouse_move` | `dx, dy, device` |
| `device_added`, `device_removed` | `name, path, kind` |

Keys and buttons accept numeric codes or names.
