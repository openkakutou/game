; Mannequin: buttons mapped to its own moves: jab, cross, kick, crouching punch,
; sweep, jump kick, throw, and a dive with a quarter circle forward (movelist.dat
; lists them). The computer's own play is in the [Statedef -1] states below the
; moves, gated on AILevel.

[Remap]
x = x
y = y
z = z
a = a
b = b
c = c
s = s

[Defaults]
command.time = 15
command.buffer.time = 1

[Command]
name = "x"
command = x
time = 1

[Command]
name = "y"
command = y
time = 1

[Command]
name = "a"
command = a
time = 1

[Command]
name = "b"
command = b
time = 1

; Quarter circle forward then x, within a third of a second.
[Command]
name = "dive"
command = ~D, DF, F, x
time = 20

[Command]
name = "holddown"
command = /$D
time = 1

; Added by this repository: the walk of common1.cns reads these.
[Command]
name = "holdfwd"
command = /$F
time = 1

[Command]
name = "holdback"
command = /$B
time = 1

[Statedef -1]

[State -1, Dive]
type = ChangeState
value = 1000
triggerall = command = "dive"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Throw]
type = ChangeState
value = 800
triggerall = command = "b"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Sweep]
type = ChangeState
value = 440
triggerall = command = "a"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

[State -1, Crouching punch]
type = ChangeState
value = 400
triggerall = command = "x"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

; Cross after a jab that hit, kick after a cross that hit: a chain.
[State -1, Chain, cross]
type = ChangeState
value = 210
triggerall = command = "y"
trigger1 = stateno = 200
trigger1 = movehit

[State -1, Chain, kick]
type = ChangeState
value = 230
triggerall = command = "a"
trigger1 = stateno = 210
trigger1 = movehit

[State -1, Jump kick]
type = ChangeState
value = 600
triggerall = command = "a"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Jab]
type = ChangeState
value = 200
triggerall = command = "x"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Cross]
type = ChangeState
value = 210
triggerall = command = "y"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Kick]
type = ChangeState
value = 230
triggerall = command = "a"
trigger1 = statetype = S
trigger1 = ctrl

;---------------------------------------------------------------------------
; The computer's own play, gated on AILevel (1 to 8, 0 for a person): the same
; moves a person makes, through the same states. Variables: var(3) the ticks
; left of a guard decided on the opponent's attack, var(4) 1 while the
; opponent's attack has been seen, var(5) and var(6) this tick's rolls (0 to
; 999), var(7) the ticks left of a wait. The jammed inputs of the engine's CPU
; are silenced: the states below are the whole of its play. What decides a round
; (the first blow, the guard, how often it attacks) grows slowly up to level 4,
; the default, which a player who chains blows can beat, then fast to level 8.
[State -1, AI quiet]
type = AssertSpecial
trigger1 = AILevel > 0
flag = NoAIButtonJam
ignorehitpause = 1

[State -1, AI roll 1]
type = VarRandom
trigger1 = AILevel > 0
v = 5
range = 0, 999
ignorehitpause = 1

[State -1, AI roll 2]
type = VarRandom
trigger1 = AILevel > 0
v = 6
range = 0, 999
ignorehitpause = 1

; The fight does not open with a blow: the first second, the fighter stands
; and watches.
[State -1, AI opening]
type = VarSet
trigger1 = AILevel > 0
trigger1 = RoundState != 2
v = 7
value = 60
ignorehitpause = 1

[State -1, AI count down guard]
type = VarAdd
trigger1 = AILevel > 0
trigger1 = var(3) > 0
v = 3
value = -1
ignorehitpause = 1

[State -1, AI count down wait]
type = VarAdd
trigger1 = AILevel > 0
trigger1 = var(7) > 0
v = 7
value = -1
ignorehitpause = 1

; The opponent starts an attack within reach: guard it, now and then, more at
; a higher level.
[State -1, AI guard the attack]
type = VarSet
trigger1 = AILevel > 0
trigger1 = RoundState = 2
trigger1 = P2MoveType = A
trigger1 = var(4) = 0
trigger1 = P2BodyDist X < 120
trigger1 = var(5) < 30 + AILevel * AILevel * 12
v = 3
value = 24
ignorehitpause = 1

[State -1, AI attack seen]
type = VarSet
trigger1 = AILevel > 0
v = 4
value = (P2MoveType = A)
ignorehitpause = 1

[State -1, AI guard]
type = AssertSpecial
trigger1 = AILevel > 0
trigger1 = var(3) > 0
flag = AutoGuard
ignorehitpause = 1

; A low attack is guarded crouching, from the third level.
[State -1, AI crouch to guard]
type = ChangeState
value = 11
triggerall = AILevel >= 3
triggerall = RoundState = 2
triggerall = var(3) > 0
triggerall = P2StateType = C
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI stand up again]
type = ChangeState
value = 12
triggerall = AILevel > 0
trigger1 = StateNo = 11
trigger1 = Ctrl
trigger1 = var(3) <= 0
trigger1 = P2StateType != C

; A wait now and then, more often at a low level: the fighter stands.
[State -1, AI wait]
type = VarSet
trigger1 = AILevel > 0
trigger1 = RoundState = 2
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger1 = var(7) <= 0
trigger1 = var(3) <= 0
trigger1 = var(5) < 30 - AILevel * 3
v = 7
value = 20 + var(6) / 16
ignorehitpause = 1

; Chain after a hit that landed, more often at a high level.
[State -1, AI chain, cross]
type = ChangeState
value = 210
triggerall = AILevel > 0
triggerall = StateNo = 200
triggerall = MoveHit
trigger1 = var(5) < 100 + AILevel * 60

[State -1, AI chain, kick]
type = ChangeState
value = 230
triggerall = AILevel > 0
triggerall = StateNo = 210
triggerall = MoveHit
trigger1 = var(5) < 100 + AILevel * 60

; The opponent attacks while the guard was not decided: step back, now and
; then.
[State -1, AI step back]
type = ChangeState
value = 701
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = P2MoveType = A
triggerall = P2BodyDist X < 90
triggerall = var(5) >= 700
triggerall = var(5) < 700 + AILevel * 20
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

; In reach of the opponent: an attack, by distance. The chance of a start per
; tick rises with the level.
; Right against the opponent: strike first, the closer the more surely, more at a
; higher level.
[State -1, AI strike first]
type = ChangeState
value = 200
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = P2StateType != A
triggerall = P2BodyDist X < 30
triggerall = var(5) < 10 + AILevel * AILevel * AILevel * AILevel / 11
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI throw]
type = ChangeState
value = 800
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2StateType != A
triggerall = P2MoveType != H
triggerall = P2BodyDist X < 22
triggerall = var(5) < 30 + AILevel * 14
triggerall = var(6) < 260
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI dive]
type = ChangeState
value = 1000
triggerall = AILevel >= 5
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2BodyDist X = [75, 125]
triggerall = var(5) < 6 + AILevel * 3
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI sweep]
type = ChangeState
value = 440
triggerall = AILevel >= 2
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2StateType != A
triggerall = P2BodyDist X = [30, 62]
triggerall = var(5) < 10 + AILevel * 6
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI kick]
type = ChangeState
value = 230
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2BodyDist X < 66
triggerall = var(5) < 16 + AILevel * AILevel * 5 / 4
triggerall = var(6) < 300
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI cross]
type = ChangeState
value = 210
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2BodyDist X < 58
triggerall = var(5) < 16 + AILevel * AILevel * 5 / 4
triggerall = var(6) < 600
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

[State -1, AI jab]
type = ChangeState
value = 200
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2BodyDist X < 55
triggerall = var(5) < 16 + AILevel * AILevel * 5 / 4
trigger1 = StateNo = 0
trigger1 = Ctrl
trigger2 = StateNo = 700
trigger2 = Ctrl

; Too far to attack: come closer, unless waiting or guarding.
[State -1, AI approach]
type = ChangeState
value = 700
triggerall = AILevel > 0
triggerall = RoundState = 2
triggerall = var(3) <= 0
triggerall = var(7) <= 0
triggerall = P2BodyDist X >= 50
triggerall = P2MoveType != A
trigger1 = StateNo = 0
trigger1 = Ctrl

