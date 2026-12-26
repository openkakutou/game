-- Ikemen GO external module for the game's differential traces (game item
-- 051). Loaded with -loadmotif: it plays the replay named by OK_REPLAY and
-- gives after each frame, as IKEMEN_DUMP lines, the state of both fighters (the
-- engine's okdiff.lua keys) and what the game adds: the camera, the round
-- timer, each side's combo and rounds won. The keys are the JSON names of
-- Frame and Camera in native/internal/differential/frame.go (a test checks it).
-- A nightly prints what __ikemen_debug_dump returns (-debugdump); v1.0.0 has no
-- such option, and with OK_DUMP=module the module prints the lines itself.
--
-- With OK_SHOTS set it also films the match for the side-by-side video
-- (docs/fidelity-videos.md): it pauses after each simulation tick, takes a
-- screenshot, and resumes when the image is whole, which lets one tick
-- run. A paused match reads no replay input. Each screenshot is announced
-- with "OKSHOT <tick>" (the Nth image of the folder is the Nth line), and the
-- trace has one line per tick. Ikemen GO draws at a fixed rate and skips
-- drawing when late, so a run at its own pace shoots a quarter of the ticks.
local replay = os.getenv('OK_REPLAY')
if replay ~= nil and replay ~= '' then
	print('okgame: enterReplay ' .. tostring(enterReplay(replay)))
end

local shots = os.getenv('OK_SHOTS')
local filming = shots ~= nil and shots ~= ''
local lastShot, shotFile, shotsAsked = -1, nil, 0
-- Ikemen GO numbers its screenshots 000 to 998 (image.go, requestScreenshot).
local maxShots = 999
if filming then
	-- Every filtering off, as the game draws.
	modifyGameOption('Video.RGBSpriteBilinearFilter', false)
	modifyGameOption('Video.WindowScaleMode', false)
end

-- imageWritten tells whether the screenshot is whole: Ikemen GO creates the
-- file, then encodes the PNG in the background, and a PNG ends with its IEND
-- chunk and that chunk's CRC.
local function imageWritten(name)
	local f = io.open(name, 'rb')
	if f == nil then return false end
	local tail = nil
	if f:seek('end', -8) ~= nil then tail = f:read(8) end
	f:close()
	return tail == 'IEND\174B`\130'
end

-- film is called after each simulation tick, and each drawn frame while the
-- match is paused. It reports whether this is a new tick.
local function film()
	if gameTime() ~= lastShot then
		if shotsAsked >= maxShots then
			if not imageWritten(shotFile) then return false end
			esc(true)
			return false
		end
		lastShot = gameTime()
		shotFile = string.format('Ikemen_GO%03d.png', shotsAsked)
		shotsAsked = shotsAsked + 1
		togglePause(true)
		screenshot()
		print('OKSHOT ' .. lastShot)
		return true
	end
	if imageWritten(shotFile) then togglePause(false) end
	return false
end

function __ikemen_debug_dump()
	if filming and not film() then return nil end
	if not player(1) or not player(2) then return nil end
	local out = {
		t = gameTime(), rs = roundState(), p = {},
		cam = {x = cameraPosX(), y = cameraPosY(), z = cameraZoom()},
		tr = timeRemaining(), cb = {}, rw = {},
	}
	for i = 1, 2 do
		player(i)
		table.insert(out.p, {
			st = stateNo(), an = anim(), el = animElemNo(0),
			-- posX is relative to the camera: add it back for the stage position.
			x = posX() + cameraPosX(), y = posY(), vx = velX(), vy = velY(),
			life = life(), pow = power(), ctrl = ctrl(),
			mt = moveType(), sty = stateType(),
			mc = moveContact(), mh = moveHit(), mg = moveGuarded(),
		})
		table.insert(out.cb, comboCount())
		table.insert(out.rw, roundsWon())
	end
	return out
end

local function json(value)
	if type(value) == 'number' then return string.format('%.17g', value) end
	if type(value) ~= 'table' then
		if type(value) == 'string' then return '"' .. value .. '"' end
		return tostring(value)
	end
	local parts = {}
	if #value > 0 then
		for _, item in ipairs(value) do table.insert(parts, json(item)) end
		return '[' .. table.concat(parts, ',') .. ']'
	end
	for key, item in pairs(value) do table.insert(parts, '"' .. key .. '":' .. json(item)) end
	return '{' .. table.concat(parts, ',') .. '}'
end

-- Two places see a frame. The hook 'loop' runs once a tick, after the
-- fighters and the lifebar and before the drawing. The debug status is asked
-- for each frame drawn, and for no other: a frame without its OKGAME_DRAWN is
-- one the program skipped (record.sh refuses the recording), and in the KO slow
-- motion, several frames to a tick, only it sees the last one, where the tick
-- ends. The first line of a tick is the one kept (ParseStdout).
local printsFrames = os.getenv('OK_DUMP') == 'module'

local function printFrame()
	if not printsFrames then return end
	local frame = __ikemen_debug_dump()
	if frame ~= nil then print('IKEMEN_DUMP:' .. json(frame)) end
end

function okgameDrawn(playerNo)
	if playerNo ~= 1 then return '' end
	print('OKGAME_DRAWN:' .. gameTime())
	printFrame()
	return ''
end

local shown = false
local function turn()
	if not shown then
		shown = true
		loadDebugStatus('okgameDrawn')
		toggleDebugDisplay(true)
	end
	print('OKGAME_TURN:' .. gameTime())
	printFrame()
end
-- The debug display would show on the screenshots.
if not filming then hook.add('loop', 'okgame', turn) end
