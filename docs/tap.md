# micom-tap: the stock software on the real micom

`cmd/micom-tap` lets the stock head-unit software, run under QEMU on a laptop, talk to the car's real micom
through a unit that carries the link, and records everything that crosses. The stock apps then show real
data, and what they send is logged in full. A web panel shows the traffic and decides, frame by frame,
which of the SoC's writes reach the car.

```
laptop                                                      unit (Linux, in the car)
stock Android in QEMU                                       micom-tap relay
  micomd -> /dev/ttyTCC2                                      the micom's tty <-> TCP
    QEMU chardev (unix socket) <- micom-tap proxy ---WiFi--->   (a byte pipe)
                                    log + panel + write policy
```

- **relay** (on the unit): a byte pipe between the micom's tty and a TCP port. One client at a time, the
  newest. It knows nothing of frames.
- **proxy** (on the laptop): the SoC's end of the link. Bytes from the micom go to the SoC at once and
  untouched (a copy is decoded for the log and the panel). Bytes from the SoC are cut into frames, and each is
  passed to the car or held back by the policy.

## Run

On the unit, with whatever else owns the micom's tty stopped (`micom-livi`, `micomd`: the micom takes one
SoC), and a build for it (`GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build ./cmd/micom-tap`):

```sh
micom-tap relay -tty /dev/ttyTCC2 -listen 0.0.0.0:5577
```

Anyone who can reach that port writes to the micom: bind it to the WiFi interface of a network you trust, or
keep `127.0.0.1` and tunnel (`ssh -L 5577:127.0.0.1:5577 unit`).

On the laptop, QEMU as `tools/tcc803x-qemu` runs it, its micom UART served on a socket:

```sh
MICOM=unix:$SOCK,server=on,wait=off ... ./run.sh          # the stock system
micom-tap proxy -soc unix:$SOCK -car UNIT:5577 -log tap.jsonl      # then open http://127.0.0.1:8080/
```

`-soc` and `-car` dial; `-soc-listen` and `-car-listen` wait instead (a QEMU chardev that dials, a relay behind
NAT that dials out). Addresses are `unix:PATH`, `tcp:HOST:PORT` or `HOST:PORT`. `-variant` names the car
(default `kia-ev6-gen5w`); it names the frames and says which are dangerous.

## Writes

Nothing the SoC sends reaches the car at first (preset **monitor**), except the link's own frames and requests for data (below): the SoC's
hello and the CPU-alive reply, start and stop (`8a 01 01 01`, cmd `01 0f 10 11`). Holding those back makes the
micom reset the SoC after about 12 missed alive pings, so no policy touches them.

| preset | known, not dangerous | dangerous (the variant says) | frames the variant does not name |
|---|---|---|---|
| monitor | held | held | held |
| normal | pass | held | pass |
| passthrough | pass | pass | pass |

(All three also pass probable reads, below.) The panel's switches are those columns; a choice on a row (default, pass, hold) beats them, and a group
header sets all its rows. `-policy FILE` keeps the choices across runs (the file wins over `-preset`).
Held frames are logged as such and counted; the SoC is not told, so the stock UI shows the setting failing.

**Probable reads.** A frame with no payload asks the micom for data (stock's start-up reads are such frames), and
held back it is an answer the stock UI never gets. With "pass probable reads" on (the default in every preset)
an empty-payload frame passes whatever it is named, unless the variant marks it dangerous or you hold it on its
row; it shows in the log as `pass` with the reason. That empty means read is a pattern read off the start-up
reads (`docs/fake-micom.md`), not proven for every frame: switch it off to hold them too.

Frames the variant does not name appear as `?HDR/CMD` rows once seen.

The panel is one page of [Alpine.js](https://alpinejs.dev) and [Tailwind CSS](https://tailwindcss.com) (the
browser build), vendored unmodified in `cmd/micom-tap/web/` and embedded in the binary, so it needs no network
(licences: `web/LICENSES.md`).

## Log

`-log FILE` writes JSON lines in `micomd -record` format, seen from the SoC (`tx` = SoC to micom, `rx` = micom
to SoC), so `micom-fake -replay` and the other tooling read it: `{"t":..,"dir":"tx","frame":"ff..","name":"ev-utility-mode"}`.
A tx frame the policy held back has `"blocked":true`, one that passed it while the car side was down
`"nolink":true`. The panel's Download is the last thousand frames in the same shape.

## Safety

- The panel can let writes through to a car. It listens on `127.0.0.1:8080` by default, answers only requests
  addressed by an IP or `localhost` (against DNS rebinding), and refuses a policy change that is cross-origin or
  not `application/json`. Do not expose it to a network you do not trust.
- The stock software writes by itself at start-up (the off-peak and schedule defaults, EV flags) and on any tap in
  its UI. Start in monitor, and look at what it sends before letting any of it through.
- The micom's power sequencing is answered by the stock software under QEMU, not by the unit's OS. An ACC-off
  makes the emulated Android shut down while the unit stays up until the micom cuts its power. Do not use this to
  test shutdown.
- The relay is a byte pipe and cannot hold anything back: the policy lives in the proxy. A client of the relay
  other than the proxy is not under it.

## Tested, and not

Tested: the proxy and relay logic (framing across chunks, the policy, the panel's API and its refusals) against
pipes and loopback sockets, and the whole chain on a laptop against `micom-fake` with a scripted SoC (hello
passes, the micom's boot record reaches the SoC, writes are held, and one passes after the panel allows it),
with the panel driven in a browser (presets, per-row and per-group choices, the switches, the filters).
Not tested: the relay on a unit's tty, QEMU's stock system through it, and the link's timing over WiFi.
