# TODO

From a survey of the stock V015 apps (2026-12, code only, nothing seen from a car). Frames are the HEV
header `88 0c 01 0c` (func 0x0Cxx) unless noted.

## Check on a car first (micom-tap, monitor preset, car plugged in and ready)

- Does stock send 0x0C5E (setVCMSCurrent: `[1|2|3]`, then `[00]` after 120 ms, read back from
  VCMS_CHGINCURRMODSTA) or 0x0C5B for the charging current? TAppEV3 (`a/a/c.java` cases 27/28,
  `a/a/a.java` `ac()`) uses 0x0C5E when VCMS_RDY == 1 and 0x0C5B only otherwise; `ev-charging-current` models
  only 0x0C5B, from a capture where VCMS was not ready.
- Does it send 0x0C14 `[01]` (TMU ready, EV app start), 0x0C56 `[01]` (EV support, micom ready) and 0x0C60 (latch
  hold: `[02]` at ACC status 6, `[01]` 1 s after status 0/2)? Add them if so.

## Fix

- `ev-v2l-limit` and its readback: stock writes round(pct / 0.5) and reads raw x 0.5, range 20-80 % (`a/f.java`
  J()); stock writes 20 % itself when the car reports out of range. Idle values after a write are not all 0:
  0x0C6B and 0x0C6C return to 3, 0x0C69 and 0x0C5A to 0xff.
- `clock_tx` (`c2 43 00 43`) is the climate TX channel (HKMC_Climate); the name misleads.

## Add

1. Generic USM set: header `92 11 01 11`, cmd = func & 0xff, payload `[item, value]`; unlocks HKMC_VehicleSetting
   (790 calls, groups 0x1101-0x1135). EV page: 0x1B/5 charge connector lock (2 always, 1 while charging, 3
   do not lock), 0x1B/4 smart regen (toggles 1/2, which is on unproven), 0x1B/0x0B tow weight, 0x1B/9 VESS
   guide level, 0x31/0 deceleration, 0x31/1 link to route. Stock sends 0x31 items 0/1 where the stock table and
   the readbacks number them 1/2: send what stock sends, confirm by readback. Tow weight has a second setter,
   0x1133 item 0 (VehicleSetting): which one the EV6 honours is unknown.
2. `ev-charge-stop`: 0x0C6C `[01]`, then `[03]` after 120 ms; stock shows the button while VCMS_CHGSTOP_STA == 1
   with the car VCMS-ready and charging. Dangerous: ends a charge.
3. `ev-v2l-mode`: 0x0C57 `[1]` start, `[2]` stop, then `[0]` after 120 ms. Start offered at VCMS_RDY == 1, charge
   alarm status 4 and V2L mode 2; stop at status 9 and mode 1. Dangerous: switches HV output to a load.
4. `ev-pnc` (Plug & Charge): 0x0C6B toggles 1/2, then `[03]`; decode PNC_MODE_STA.
5. Decode the HEV items stock reads that no message names: PNC_MODE_STA, VCMS_CHGSTOP_STA,
   VCMS_V2L_EST_DISCHG_RMNTIME, VCU_DTE_V2L_VAL, VCMS_V2X_DIS_OP_FLAG, VCU_HV_BATT_AUTO_DCH_OP_STA, OBC_ACPWRDIS,
   CHG_FINISHED_FOR_OBC, CR_BMS_SOC_PC.
6. Climate writes on `c2 43 00 43`: cmd is the TE_TX_IL ordinal (0x11/0x12 driver temp, 0x13 blower, 0x14 mode,
   0x15 auto, 0x16 AC, 0x17 intake, 0x18 defog, 0x26 off, 0x29 sync, 0x2A driver only, 0x2B heat, 0x2C/0x2D
   passenger temp), payload `[value]`, 1 a press. Per-control values still need a pass over ClimateManager.
7. Low value: nav precondition 0x0C63/0x0C64; GT max power 0x0C69; auto-discharge 0x0C6D; EV reset 0x0C61
   (dangerous); legacy 0x0C13; System drive-mode and ambient-light writes (0x0180, 0x015B-0x015F, 0x013E/0x013F,
   0x0187, 0x018A: payloads not decoded).

Kia Connect (HKMC_TAppService) reaches the car through the micom: TMU1 frames `c7 40 00 40` (variant `tmu-*`), decoded from
stock but not seen from a car; no remote engine start found (climate, charge, IG3 relay only). Payloads of TEMPMD/TEMPSET/
IG3RLY undecoded; the trigger (cloud push over the modem) has no Linux equivalent.

## micom-tap

- Run the relay on a unit's tty and the proxy against QEMU's stock system; both untested (docs/tap.md).
- A fake ack for held writes (the variant's `reflects:`), so the stock UI round-trips instead of showing a failure.
