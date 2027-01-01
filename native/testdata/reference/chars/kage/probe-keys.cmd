; Kage's commands. Six buttons, from the fast and weak to the slow and strong: punches x, y, z, kicks a, b, c.

[Defaults]
command.time = 15
command.buffer.time = 1

[Command]
name = "super"
command = ~D, DF, F, D, DF, F, x
time = 30

[Command]
name = "super"
command = ~D, DF, F, D, DF, F, y
time = 30

[Command]
name = "super"
command = ~D, DF, F, D, DF, F, z
time = 30

[Command]
name = "decoy"
command = ~F, DF, D, DB, B, x
time = 26

[Command]
name = "decoy"
command = ~F, DF, D, DB, B, y
time = 26

[Command]
name = "decoy"
command = ~F, DF, D, DB, B, z
time = 26

[Command]
name = "flurry x"
command = ~D, DF, F, x
time = 15

[Command]
name = "flurry y"
command = ~D, DF, F, y
time = 15

[Command]
name = "flurry z"
command = ~D, DF, F, z
time = 15

[Command]
name = "pounce a"
command = ~D, DF, F, a
time = 15

[Command]
name = "pounce b"
command = ~D, DF, F, b
time = 15

[Command]
name = "pounce c"
command = ~D, DF, F, c
time = 15

[Command]
name = "shadow x"
command = ~D, DB, B, x
time = 15

[Command]
name = "shadow y"
command = ~D, DB, B, y
time = 15

[Command]
name = "shadow z"
command = ~D, DB, B, z
time = 15

[Command]
name = "teleport a"
command = ~D, DB, B, a
time = 15

[Command]
name = "teleport b"
command = ~D, DB, B, b
time = 15

[Command]
name = "teleport c"
command = ~D, DB, B, c
time = 15

[Command]
name = "FF"
command = F, F
time = 10

[Command]
name = "BB"
command = B, B
time = 10

[Command]
name = "recovery"
command = x+y
time = 1

[Command]
name = "recovery"
command = y+z
time = 1

[Command]
name = "recovery"
command = x+z
time = 1

[Command]
name = "recovery"
command = a+b
time = 1

[Command]
name = "recovery"
command = b+c
time = 1

[Command]
name = "recovery"
command = a+c
time = 1

[Command]
name = "x"
command = x
time = 1

[Command]
name = "y"
command = y
time = 1

[Command]
name = "z"
command = z
time = 1

[Command]
name = "a"
command = a
time = 1

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Command]
name = "start"
command = s
time = 1

[Command]
name = "holdfwd"
command = /$F
time = 1

[Command]
name = "holdback"
command = /$B
time = 1

[Command]
name = "holdup"
command = /$U
time = 1

[Command]
name = "holddown"
command = /$D
time = 1

; The commands probe-shifts.cns and probe-commands.cns read: ea is made true by AssertCommand only, the others by the keys held

[Command]
name = "ea"
command = ~D, U
time = 1

[Command]
name = "ha"
command = /a
time = 1

[Command]
name = "hb"
command = /b
time = 1

[Command]
name = "hc"
command = /c
time = 1

[Command]
name = "hx"
command = /x
time = 1

[Command]
name = "hy"
command = /y
time = 1

[Command]
name = "hz"
command = /z
time = 1

[Command]
name = "hU"
command = /U
time = 1

[Statedef -1]

[State -1, Super]
type = ChangeState
value = 3000
triggerall = command = "super"
triggerall = power >= 1000
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 210 || stateno = 230 || stateno = 240 || stateno = 400 || stateno = 410 || stateno = 430 || stateno = 440
trigger2 = movecontact
trigger3 = stateno = 1200
trigger3 = var(6) >= 4

[State -1, Decoy]
type = ChangeState
value = 1400
triggerall = command = "decoy"
triggerall = power >= 100
trigger1 = statetype != A
trigger1 = ctrl

[State -1, Flurry]
type = ChangeState
value = 1200
triggerall = command = "flurry x" || command = "flurry y" || command = "flurry z"
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 210 || stateno = 230 || stateno = 240 || stateno = 400 || stateno = 410 || stateno = 430 || stateno = 440
trigger2 = movecontact

[State -1, Pounce]
type = ChangeState
value = 1300
triggerall = command = "pounce a" || command = "pounce b" || command = "pounce c"
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 210 || stateno = 230 || stateno = 240 || stateno = 400 || stateno = 410 || stateno = 430 || stateno = 440
trigger2 = movecontact

[State -1, Diving claws]
type = ChangeState
value = 1120
triggerall = command = "pounce a" || command = "pounce b" || command = "pounce c"
triggerall = Pos Y < -80
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Shadows]
type = ChangeState
value = 1050
triggerall = command = "shadow x" || command = "shadow y" || command = "shadow z"
triggerall = map(shadows) = 0
triggerall = NumHelper(1060) = 0
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 210 || stateno = 230 || stateno = 240 || stateno = 400 || stateno = 410 || stateno = 430 || stateno = 440
trigger2 = movecontact

[State -1, Teleport]
type = ChangeState
value = 1000
triggerall = command = "teleport a" || command = "teleport b" || command = "teleport c"
trigger1 = statetype != A
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 210 || stateno = 230 || stateno = 240 || stateno = 400 || stateno = 410 || stateno = 430 || stateno = 440
trigger2 = movecontact

[State -1, Wall jump, away from a wall behind]
type = ChangeState
value = 1100
triggerall = map(walls) < 2
triggerall = Pos Y < -60
triggerall = command = "holdfwd"
triggerall = BackEdgeBodyDist < 12
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Wall jump, away from a wall in front]
type = ChangeState
value = 1100
triggerall = map(walls) < 2
triggerall = Pos Y < -60
triggerall = command = "holdback"
triggerall = FrontEdgeBodyDist < 12
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Throw]
type = ChangeState
value = 800
triggerall = command = "y" || command = "z"
triggerall = command = "holdfwd" || command = "holdback"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl
trigger1 = P2BodyDist X < 64
trigger1 = P2StateType != A
trigger1 = P2MoveType != H

[State -1, Run forward]
type = ChangeState
value = 100
trigger1 = command = "FF"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Hop back]
type = ChangeState
value = 105
trigger1 = command = "BB"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Taunt]
type = ChangeState
value = 195
trigger1 = command = "start"
trigger1 = statetype != A
trigger1 = ctrl

; When several buttons are pressed together, the strongest wins. A light blow that lands goes on with another light one.

[State -1, Both claws]
type = ChangeState
value = 220
triggerall = command = "z"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, High kick]
type = ChangeState
value = 250
triggerall = command = "c"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Cross]
type = ChangeState
value = 210
triggerall = command = "y"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Front kick]
type = ChangeState
value = 240
triggerall = command = "b"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl

[State -1, Claw]
type = ChangeState
value = 200
triggerall = command = "x"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 230 || stateno = 400 || stateno = 430
trigger2 = movecontact

[State -1, Low kick]
type = ChangeState
value = 230
triggerall = command = "a"
triggerall = command != "holddown"
trigger1 = statetype = S
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 230 || stateno = 400 || stateno = 430
trigger2 = movecontact

[State -1, Rising claws]
type = ChangeState
value = 420
triggerall = command = "z"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

[State -1, Sweep]
type = ChangeState
value = 450
triggerall = command = "c"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

[State -1, Crouching cross]
type = ChangeState
value = 410
triggerall = command = "y"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

[State -1, Long low kick]
type = ChangeState
value = 440
triggerall = command = "b"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl

[State -1, Crouching claw]
type = ChangeState
value = 400
triggerall = command = "x"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 230 || stateno = 400 || stateno = 430
trigger2 = movecontact

[State -1, Crouching kick]
type = ChangeState
value = 430
triggerall = command = "a"
triggerall = command = "holddown"
trigger1 = statetype = C
trigger1 = ctrl
trigger2 = stateno = 200 || stateno = 230 || stateno = 400 || stateno = 430
trigger2 = movecontact

[State -1, Air claws]
type = ChangeState
value = 620
triggerall = command = "z"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Air kick]
type = ChangeState
value = 650
triggerall = command = "c"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Air cross]
type = ChangeState
value = 610
triggerall = command = "y"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Air round kick]
type = ChangeState
value = 640
triggerall = command = "b"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Air punch]
type = ChangeState
value = 600
triggerall = command = "x"
trigger1 = statetype = A
trigger1 = ctrl

[State -1, Air knee]
type = ChangeState
value = 630
triggerall = command = "a"
trigger1 = statetype = A
trigger1 = ctrl
