-- Ikemen GO external module for the game's differential traces (game item
-- 051). Loaded with -loadmotif: it plays the replay named by OK_REPLAY and
-- gives after each frame, as IKEMEN_DUMP lines, the state of both fighters (the
-- engine's okdiff.lua keys) and what the game adds: the camera, the round
-- timer, each side's combo, rounds won and points. The keys are the JSON names of
-- Frame and Camera in native/internal/differential/frame.go (a test checks it).
-- A nightly prints what __ikemen_debug_dump returns (-debugdump); v1.0.0 has no
-- such option, and with OK_DUMP=module the module prints the lines itself.
--
-- With OK_SHOTS set it also films the match (docs/fidelity-videos.md): one
-- image per tick, that of the first frame drawn at the tick (in the KO slow motion the last of
-- the frames it takes, on which the match time moves on), announced with
-- "OKSHOT <tick>" (the Nth image of the folder is the Nth line). OK_SHOTS_AT, a
-- list of ticks, films these only and ends the match after the last. Ikemen GO
-- skips the drawing of a late frame, but never when the last drawing is more than
-- 250 ms old (System.await): a pause in each frame drawn makes the next one drawn.
-- Nothing else changes: the match, its KO slow motion included, runs as it does
-- without images. Fewer images than lines means that a frame was skipped all the same.
local replay = os.getenv('OK_REPLAY')
if replay ~= nil and replay ~= '' then
	print('okgame: enterReplay ' .. tostring(enterReplay(replay)))
end

local shots = os.getenv('OK_SHOTS')
local filming = shots ~= nil and shots ~= ''
local shotsAsked, lastShot, lastDrawn = 0, 0, -1
-- Ikemen GO numbers its screenshots 000 to 998 (image.go, captureScreen).
local maxShots = 999
if filming then
	-- The debug display is what tells that a frame is drawn: its text has no size.
	loadDebugFont(gameOption('Debug.Font'), 0)
end

-- The ticks OK_SHOTS_AT names, nil for all of them.
local wantedTicks, lastWanted = nil, 0
for tick in string.gmatch(os.getenv('OK_SHOTS_AT') or '', '%d+') do
	wantedTicks = wantedTicks or {}
	wantedTicks[tonumber(tick)] = true
	lastWanted = math.max(lastWanted, tonumber(tick))
end

local function isWanted(tick)
	if shotsAsked >= maxShots or tick <= lastShot then return false end
	return wantedTicks == nil or wantedTicks[tick] == true
end

-- film asks for the image of the frame being drawn when it is the first of a
-- wanted tick, and ends the match when there is nothing left to film.
local function film()
	local tick = gameTime()
	if isWanted(tick) then
		shotsAsked = shotsAsked + 1
		lastShot = tick
		screenshot()
		print('OKSHOT ' .. tick)
		return
	end
	local over = shotsAsked >= maxShots or (wantedTicks ~= nil and tick > lastWanted)
	if over then esc(true) end
end

-- The frames before a wanted tick are paused too, so that they are drawn: a skipped frame records no afterimage and
-- leaves the effects as they were (System.cueDraw, v1.0.0, system.go:2767), which its picture would show. 120 ticks are
-- more than the trails and the sparks of our characters last.
local function shotIsNear()
	for tick = gameTime(), gameTime() + 120 do
		if isWanted(tick) then return true end
	end
	return false
end

function __ikemen_debug_dump()
	if not player(1) or not player(2) then return nil end
	local out = {
		t = gameTime(), rs = roundState(), p = {},
		cam = {x = cameraPosX(), y = cameraPosY(), z = cameraZoom()},
		tr = timeRemaining(), cb = {}, rw = {}, sc = {},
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
		table.insert(out.sc, score())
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
	lastDrawn = gameTime()
	if filming then
		film()
		if shotIsNear() then os.execute('sleep 0.26') end
	end
	return ''
end

local shown = false
local function turn()
	if not shown then
		shown = true
		-- OK_BOXES shows the hit and hurt boxes (video.sh -boxes).
		if os.getenv('OK_BOXES') == '1' then toggleClsnDisplay(true) end
		loadDebugStatus('okgameDrawn')
		toggleDebugDisplay(true)
	end
	print('OKGAME_TURN:' .. gameTime())
	printFrame()
	-- The first tick, or the one before was skipped (the loading is late): the next
	-- one is not. Only tick 1 may be without an image.
	local previousMissed = lastDrawn ~= gameTime() - 1
	if filming and previousMissed and shotIsNear() then os.execute('sleep 0.26') end
end
hook.add('loop', 'okgame', turn)
