-- Pind example

-- Log connected and disconnected devices
pind.on("device_added", function(name, path, kind)
	print(string.format("[+] %s: %s (%s)", kind, name, path))
end)

pind.on("device_removed", function(name, path, kind)
	print(string.format("[-] %s: %s (%s)", kind, name, path))
end)

-- List connected keyboards and mice
local function list_devices()
	for _, d in ipairs(pind.devices.keyboards()) do
		print("keyboard", d.name, d.path)
	end
	for _, d in ipairs(pind.devices.mice()) do
		print("mouse", d.name, d.path)
	end
end

-- Keep track of pressed keys
local held = {}

local function track(down)
	return function(code, name)
		held[name] = down or nil
	end
end

pind.on("key_down", track(true))
pind.on("key_up", track(false))

local function ctrl_alt()
	return (held.KEY_LEFTCTRL or held.KEY_RIGHTCTRL)
		and (held.KEY_LEFTALT or held.KEY_RIGHTALT)
end

-- Type text using the virtual keyboard
local letters = {}
for c in ("abcdefghijklmnopqrstuvwxyz0123456789"):gmatch(".") do
	letters[c] = c
end
letters[" "] = "space"

local function type_text(text)
	for c in text:lower():gmatch(".") do
		if letters[c] then
			pind.keyboard.press(letters[c])
		end
	end
end

-- Release all held keys
local function release_held()
	for name in pairs(held) do
		pcall(pind.keyboard.up, name)
	end
end

-- Run commands with Ctrl+Alt+H, D or F
local hotkeys = {
	KEY_H = function() type_text("hello world") end,
	KEY_D = list_devices,
	KEY_F = function()
		pind.keyboard.down("leftshift")
		pind.keyboard.press("a")
		pind.keyboard.up("leftshift")
	end,
}

pind.on("key_down", function(code, name, device)
	if ctrl_alt() and hotkeys[name] then
		release_held()
		hotkeys[name]()
	end
end)

-- Handle mouse clicks and remap the side button
pind.on("mouse_down", function(code, name, device)
	print("mouse down", name, "on", device)
	if name == "BTN_SIDE" then
		pind.mouse.click("left")
	end
end)

pind.on("mouse_up", function(code, name)
	print("mouse up", name)
end)

-- Log large mouse movements
pind.on("mouse_move", function(dx, dy, device)
	if math.abs(dx) + math.abs(dy) > 100 then
		print(string.format("fast move %d,%d on %s", dx, dy, device))
	end
end)

-- Move the mouse with Ctrl+Alt+Arrow keys
local step = 20
local arrows = {
	KEY_LEFT  = { -step, 0 },
	KEY_RIGHT = { step, 0 },
	KEY_UP    = { 0, -step },
	KEY_DOWN  = { 0, step },
}

pind.on("key_down", function(code, name)
	print("key down", name)
	local d = arrows[name]
	if d and ctrl_alt() then
		pind.mouse.move(d[1], d[2])
	end
end)

-- Detect when a key is held and repeating
pind.on("key_repeat", function(code, name)
	if name == "KEY_ESC" then
		print("esc is being held")
	end
end)

-- Errors in callbacks are logged without stopping other callbacks
pind.on("key_down", function(code, name)
	if name == "KEY_PAUSE" then
		error("example error")
	end
end)

-- Use key and button names or their numeric codes
-- pind.keyboard.press(30)
-- pind.keyboard.press("a")
-- pind.keyboard.press("KEY_A")
-- pind.mouse.click("left")
-- pind.mouse.click("BTN_LEFT")
-- pind.mouse.click(0x110)
