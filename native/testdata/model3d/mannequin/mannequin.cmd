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
