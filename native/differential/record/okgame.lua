-- Ikemen GO external module for the game's differential traces (game item
-- 051). Loaded with -loadmotif: it plays the replay named by OK_REPLAY and,
-- with -debugdump, answers each frame with the state of both fighters (the
-- engine's okdiff.lua keys) and what the game adds: the camera, the round
-- timer, each side's combo and rounds won. The keys are the JSON names of
-- Frame and Camera in native/internal/differential/frame.go (a test checks it).
local replay = os.getenv('OK_REPLAY')
if replay ~= nil and replay ~= '' then
	print('okgame: enterReplay ' .. tostring(enterReplay(replay)))
end

function __ikemen_debug_dump()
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
