# TODO

From a survey of the stock V015 apps (2026-12, code only, nothing seen from a car). Frames are the HEV
header `88 0c 01 0c` (func 0x0Cxx) unless noted.

## Check on a car first (micom-tap, monitor preset, car plugged in and ready)

- Does it send 0x0C14 `[01]` (TMU ready, EV app start), 0x0C56 `[01]` (EV support, micom ready) and 0x0C60 (latch
  hold: `[02]` at ACC status 6, `[01]` 1 s after status 0/2)? Add them if so.

- Seat and wheel writes: capture the frames for the stock climate screen's seat heat and ventilation (steps 2 off,
  3-5 ventilation, 6-8 heat) and the steering wheel heat (on 1, off 0), then add to_micom messages. Ventilation
  3-5 in the `seat-heat-*` decoders is from an Ioniq 6 and unseen on the EV6.

- Quiet Mode (sound settings; front seats only, lowers the volume to the quiet level on entry): captured 2026-12-09
  (scratch/panel-133632.jsonl), not yet modelled. audio_tx, no reply. On: 0x0221 `[04]`, 0x0203 volume with bit 7
  (level 5, or the current level if lower), 0x0223 `[01]`, 0x0204 `[01 00]`, 0x0204 `[02 0a]`. Off: 0x0221 `[05]`,
  0x0204 `[01 0a]`, `[02 0a]`, 0x0203 the earlier level with bit 7, 0x0223 `[02]`. Not clamped while on: the volume
  then steps normally to 45. 0x0204 is `[item, value]` (catalog SOUND_SETTING), 0x0a centre; a USB source switch
  sent items 3-5 at 0x0a too. Item 1 at 0 is probably the fader all front, item 2 balance: move each one step on
  the sound screen to confirm. 0x0223 1/2 looks like the quiet flag (catalog BEEP_VOLUME, which does not fit);
  0x0221 04/05 (catalog BACK_TALK) unexplained. Then decide: one message sending the sequence, or the funcs apart.

- Custom ("My Drive") drive mode, if an EV6 has one: Kia K8 hybrid frames from github.com/dlatnqls0815-spec/mydrive-auto
  (2026-11-15, stock screen then the same call from a shell), `SystemService.setIndividualDriveMode(device, mode)`
  (binder 48 on com.hkmc.micom.system): system TX `ff 8a 01 01 01 3e 00 03 <device> <mode> <cs>`, device 1
  suspension, 2 steering (powertrain not stated), mode 0 normal, 1 sport; e.g. suspension normal `... 01 00 48`,
  sport `... 01 01 49`, steering normal `... 02 00 4b`, sport `... 02 01 4a`. The micom answers in
  SYS_DRIVE_MODE_DATA_M_RESP 0.1-0.3 s later (18 bytes: byte 2 drive mode 02 eco, 03 sport, 06 smart, 00 changing;
  byte 4 supported items, 0x60 items 1 and 2; bytes 6-7 each item's setting in 4 bits). Readback is binder 49; the
  stock screen queries binder 0x3b (`requestNewMyDriveMode 01 01`) on entry. `requestNModeData` (cmd 0x41) got no
  reply on the K8. Check the EV6 has the screen, then add `individual-drive-mode` (dangerous) with enums
  suspension/steering and normal/sport.

- Ambient temperature (0x812b C, 0x812c F, "scaling not read"): Gen5W Battery Watchdog
  (github.com/zpoon/gen5w-BatteryWatchdog, Ioniq 5) decodes the DATC raw CAN values as C = 0.5 x raw - 40 and
  F = raw - 40, 0xfe/0xff not available; opendbc's -41 C / -42 F offsets read 2 F low there. Capture the frames
  against the dash on the EV6, then add scale, offset and the invalid values. The EV6's climate_panel copy fits
  F = raw - 40 (54 F, and 0x5d at 53 F in the Climate snapshot's byte 1, 2026-12-09), but the system 0x812b/0x812c
  frames have not been seen: they may only come at start-up or on change.

- Two RHD options: the variant coding's (byte 3 bit 7, which `tbt-turn`'s roundabout remap reads) and the stock
  VehicleOptionManager's CPU-side CPU_VAR_OPT4_RHD, which this build's engineering mode does not edit. See which one
  changes the cluster's roundabout drawing, by sending 103 and 106 with each set; with RHD on and off, check that the
  cluster draws 104/107 as the remap assumes.
- CPU variant bytes 9-11: the engineering mode's options are MTC/ATC, BT name 0-5, doors (default, 2, 4, 5, sedan,
  wagon), RRCAM, RHD, LGROUP, LCODE, RCODE (none, MX, HK) and voice memo on/off (VehicleOptionManager 0-8). The
  screen's Save sends only MTC/ATC, BT name, doors and voice memo (`cpu-variant-save`, cmd 0x94, 4 bytes); RRCAM and
  RCODE are not in it. Where those land in the micom's variant bytes 9-11 is not known: send it to the emulated
  firmware (a car's coding is not to be rewritten to find out) and read the variant coding back.
- Engineering mode's micom clients (HKMC_EngineerMode a/i, names MDSVM_*, all sending as 0x8a): MD_Ver, Amp and
  TouchVersion to node 1, RxsWin ("TEST_RXSWIN", intent `com.android.engmode.action.TEST_RXSWIN`) to node 0x0a, which no
  variant has a header for (it writes the SoC's RXSWIN version to the micom: cmd 0x0c [0xfa], then cmd 0x09 with the
  HW version as ASCII ("000" if unset), then cmd 0x0c with [len, ascii] per comma-separated part of
  `ro.product.rxswin`, `_` read as space; a write, so not modelled); the reply to 0x96 is the touch-IC version strings (TouchVersionInfo; `touch-version-request` is modelled,
  the reply's byte offsets are not trusted) and 0x74 is the module versions; the EM passes 0x00 and 0x0d on. FactoryService is not one of them: it answers the factory-test intents
  (FACTORY_TEST, CPU_FACTORY_TEST, DTC_REQUEST) through MiscManager, SXM and DAB, and sends no micom frame. Still open:
  the 0x96 reply's layout, the DTC/vehicle-check path (a candidate for the VIN and `19 02 0c` reads seen
  at 00:19); the SVM test's 0xfb is now the mode query.

## Fix

- `micom-livi` takes the pack size from `-capacity-kwh` (77.4 by hand) and the pre-conditioning forecast uses it too
  (`capacityWh`). Read `BMS_EVENERGYCAPA` (HEV item 0x34, 2 Wh a step, decoded in hkmc-gen5w-ev.yaml) instead and keep
  the flag as an override; check on the car that the micom sends it (item 0x34 as its own frame is not confirmed from the EV6).

- `ev-v2l-limit` and its readback: stock writes round(pct / 0.5) and reads raw x 0.5, range 20-80 % (`a/f.java`
  J()); stock writes 20 % itself when the car reports out of range. Idle values after a write are not all 0:
  0x0C6B and 0x0C6C return to 3, 0x0C69 and 0x0C5A to 0xff.
- `clock_tx` (`c2 43 00 43`) is the climate TX channel (HKMC_Climate); the name misleads.

## Add

1. USM settings: the `usm-*` messages and their item enums cover every stock setter; decode each item's values (EV page first) and
   give them enums.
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
