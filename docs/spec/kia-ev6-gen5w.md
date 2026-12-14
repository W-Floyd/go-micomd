# Kia EV6 (CV), Mobis DAudio Plus Gen5 Wide

Variant `kia-ev6-gen5w`, extending `hkmc-gen5w-ev` (merged here).

- [How to read this](#how-to-read-this)
- [Confidence](#confidence)
- [Match](#match)
- [Headers](#headers)
- [Enums](#enums)
- [Messages from micom](#messages-from-micom)
- [Messages to micom](#messages-to-micom)
- [Signals](#signals)
- [Keys](#keys)
- [Profile (sent routinely)](#profile-sent-routinely)
- [Send (the control socket may send)](#send-the-control-socket-may-send)

## How to read this

Every frame on the serial link has this shape; the payload is what the message tables below describe, byte 0 first.

```mermaid
packet-beta
0-7: "0xff start"
8-39: "header (4 bytes)"
40-47: "cmd"
48-63: "length (payload + checksum)"
64-95: "payload ..."
96-103: "checksum"
```

The 4 header bytes are `sender receiver type func`; a header and its reverse (`0d 8f ..` and `8f 0d ..`) are the two directions of one conversation.

How well each thing is known (per message, signal or header; the files do not grade single fields):

- 🟢 **captured**: seen on the wire or on the live unit.
- 🟡 **code**: read from stock code, not yet seen to match the car.
- 🟠 **inferred**: worked out from code or the frame rule.

A message is a header plus a cmd. Find the header, then the cmd under it; its field table says which payload byte holds what.

## Confidence

| Status | Messages |
| --- | --- |
| 🟢 captured | 82 |
| 🟡 code | 408 |
| 🟠 inferred | 8 |

Not yet backed by a capture:

| Message | Header | Cmd | Status | Ref |
| --- | --- | --- | --- | --- |
| Variant code | `system_rx` | 0x17 | 🟡 code | micom firmware 0x0117 handler; 61 S5W_M micom builds in emulation (en/ko, country 01/00); EV6 V015.012 automotive-service SystemService.onVariantCode/sendVariantCodeSave, automotive VariantCoding tables |
| Module versions | `system_rx` | 0x74 | 🟡 code | EV6 V015.011 HKMC_EngineerMode VersionModule: registerCallback("MicomDataSVM", 0x8a), onEvent accepts func 0x8174 with 42+ bytes (parser needs 96), parsed by g([B); labels from res string ver_module_*; never captured |
| Version info | `system_rx` | 0x16 | 🟡 code | EV6 V015.011 automotive EngineeringModeVersion.checkVersion; EngineeringModeService.onVersion; SystemService func 0x8116 -> onVersion; HKMC_EngineerMode MicomVersionInfo (indices 1, 4, 5, 8); never captured. Payload bytes 86-89 (after the HD module) are not a field: in 134 of 208 emulated builds the cmd 0x16 handler zeroes them (memset of 4), in the other 74 it never writes them, so they carry whatever the reused reply buffer held (0xffffffff, 0x14 or 0x15, differing between requests in one session); do not read them |
| Part number | `system_rx` | 0x99 | 🟡 code | EV6 V015.011 SystemService\$MicomEventHandler SYS_PART_NUMBER_M_RESP: new String(data, US-ASCII) -> sys.product.partnumber |
| Vehicle trim | `system_rx` | 0x75 | 🟡 code | EV6 V015.011 SystemService func 0x8175 -> InitialCarInfo.setVehicleTrimInfo, USMService/BlackScreenService readers |
| Front/rear camera status | `system_rx` | 0x04 | 🟡 code | SYS_FRONT_REAR_CAMERA_STATUS_M 0x8104 -> onFRCameraStatus |
| Distance to empty | `system_rx` | 0x2a | 🟡 code | SYS_DISTANCE_TO_EMPTY_STATUS_M 0x812a -> onDTEInfoChanged(unit, bytesToInt(data, 1, 2)) |
| Ambient temperature (C) | `system_rx` | 0x2b | 🟡 code | SYS_AMBIENT_TEMP_C_STATUS_M 0x812b -> onAmbientCelciusTempChanged; scaling not read |
| Ambient temperature (F) | `system_rx` | 0x2c | 🟡 code | SYS_AMBIENT_TEMP_F_STATUS_M 0x812c -> onAmbientFahrenheitTempChanged; scaling not read |
| Audio error log, FRAM | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 0 TYPE_FRAM; codes MicomAudioManagerConstant.SoundErrorCode |
| Audio error log, CAN | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 1 TYPE_CAN; codes MicomAudioManagerConstant.SoundErrorCode |
| Audio error log, internal amp | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 2 TYPE_INTERNAL_AMP; codes MicomAudioManagerConstant.SoundErrorCode |
| Audio error log, external amp | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 3 TYPE_EXTERNAL_AMP; codes MicomAudioManagerConstant.SoundErrorCode |
| Audio error log, DSP | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 4 TYPE_DSP; codes MicomAudioManagerConstant.SoundErrorCode |
| Audio error log, voice DSP | `02 85 ?? 82` | 0x1a | 🟡 code | stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 100 TYPE_VOICE_DSP; codes MicomAudioManagerConstant.SoundErrorCode |
| Vehicle warning | `system_rx` | 0x34 | 🟡 code | SYS_VEHICLE_WARNING_M 0x8134 -> onVehicleWarningStatus(b0, b1); meaning not read |
| IGN3 status | `system_rx` | 0x35 | 🟡 code | SYS_IGN3_STATUS_M 0x8135: 1 is on -> onIGNStatus |
| DCT warning | `system_rx` | 0x38 | 🟡 code | SYS_DCT_WARNING_M 0x8138 -> onDctWarning |
| HVAC type | `system_rx` | 0x3a | 🟡 code | SYS_HVAC_TYPE_M 0x813a: stock keeps it in persist.sys.hvactype |
| Fuel type | `system_rx` | 0x3b | 🟡 code | SYS_FUEL_TYPE_M 0x813b -> SystemService.getFuelType |
| FSOC check result | `system_rx` | 0x59 | 🟡 code | SYS_FSOC_M_RESP 0x8159 -> broadcast com.mobis.action.FSOC_CHECK_RESULT with extras FSOC_CHECK_RESULT and BSOC_CHECK_RESULT; answer to fsoc request 0x0159 |
| Eco coasting status | `system_rx` | 0x5c | 🟡 code | SYS_ECO_COASTING_STATUS_M_RESP 0x815c -> SystemService.getEcoCoastingStatus |
| Terrain mode | `system_rx` | 0x64 | 🟡 code | SYS_TERRAIN_MODE_M 0x8164 -> broadcast com.mobis.action.TERRAIN_MODE_STATUS (terrainMode, support: byte 1 > 0) |
| WPC status | `system_rx` | 0x70 | 🟡 code | SYS_WPCWARNING_M_RESP 0x8170 -> broadcast com.mobis.intent.action.WPC_STATUS_CHANGED (WPC_STATUS); answer to wpc request 0x0170 |
| Class status | `system_rx` | 0x98 | 🟡 code | SYS_CLASS_STA_M_RESP 0x8198 -> onClassStatus(byteToInt(b0)); answer to class request 0x0198 |
| SYS_DRV_CUSTOM_MODE_2_M_RESP | `01 8a ?? 81` | 0x87 | 🟡 code | stock SystemService constant SYS_DRV_CUSTOM_MODE_2_M_RESP; the EV6 firmware sends it in emulation when its CAN input changes |
| SYS_IGN_AUTO_OFF_WARN_STATUS_M | `01 8a ?? 81` | 0x88 | 🟡 code | stock SystemService constant SYS_IGN_AUTO_OFF_WARN_STATUS_M; the EV6 firmware sends it in emulation when its CAN input changes |
| SYS_DRV_NEW_MY_DRV_MODE_M_RESP | `01 8a ?? 81` | 0x8a | 🟡 code | stock SystemService constant SYS_DRV_NEW_MY_DRV_MODE_M_RESP; the EV6 firmware sends it in emulation when its CAN input changes |
| HANDSHAKING_RX_SIG | `0d 8f ?? 8d` | 0x2e | 🟡 code | stock Navigation constant HANDSHAKING_RX_SIG; the EV6 firmware sends it in emulation when its CAN input changes |
| NSCC_C_REQ | `0d 8f ?? 8d` | 0x41 | 🟡 code | stock Navigation constant NSCC_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes |
| DAW_WRN_C_REQ | `0d 8f ?? 8d` | 0x44 | 🟡 code | stock Navigation constant DAW_WRN_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes |
| HDA_LINE_NUM_VAL_C_REQ | `0d 8f ?? 8d` | 0x45 | 🟡 code | stock Navigation constant HDA_LINE_NUM_VAL_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes |
| USM_UserProfile_Rx_NFC_0_Short_M PHONEPAIRINGRVALUE | `11 92 ?? 91` | 0x16 | 🟡 code | stock USM_UserProfile_Rx_NFC_0_Short_M, item 1 PHONEPAIRINGRVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 1 bits 0..1 changes |
| USM_UserProfile_Rx_NFC_0_Short_M NFC_SUPPORT_RESULT | `11 92 ?? 91` | 0x16 | 🟡 code | stock USM_UserProfile_Rx_NFC_0_Short_M, item 4 NFC_SUPPORT_RESULT (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 0 bits 0..1 changes |
| USM_UserProfile_Rx_NFC_0_Short_M OWNER_PHONERVALUE | `11 92 ?? 91` | 0x16 | 🟡 code | stock USM_UserProfile_Rx_NFC_0_Short_M, item 7 OWNER_PHONERVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 3 bits 2..3 changes |
| USM_UserProfile_Rx_NFC_0_Short_M DIGITALKEYENABLERVALUE | `11 92 ?? 91` | 0x16 | 🟡 code | stock USM_UserProfile_Rx_NFC_0_Short_M, item 8 DIGITALKEYENABLERVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 3 bits 0..1 changes |
| USM_UserProfile_Rx_NFC_1_Short_M IDRVALUE | `11 92 ?? 91` | 0x18 | 🟡 code | stock USM_UserProfile_Rx_NFC_1_Short_M, item 2 IDRVALUE (USM\$NFC1_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 1 bits 2..5 changes |
| USM_UserProfile_Rx_NFC_1_Short_M DIGITALKEYGUIDE | `11 92 ?? 91` | 0x18 | 🟡 code | stock USM_UserProfile_Rx_NFC_1_Short_M, item 4 DIGITALKEYGUIDE (USM\$NFC1_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 2 bits 0..3 changes |
| USM_HUD_SET_Disp_Ctrl_M_RESP | `11 92 ?? 91` | 0x02 | 🟡 code | stock USM\$ table HUDDisplayControl; the EV6 firmware answers its request (0x1102) in emulation with 4 bytes |
| USM_HUD_SET_Content_Selection_M_RESP | `11 92 ?? 91` | 0x03 | 🟡 code | stock USM\$ table HUDContentSelection; the EV6 firmware answers its request (0x1103) in emulation with 8 bytes |
| USM_HUD_SET_Speed_Odometer_M_RESP | `11 92 ?? 91` | 0x04 | 🟡 code | stock USM\$ table HUDSpeedOdometer; the EV6 firmware answers its request (0x1104) in emulation with 3 bytes |
| USM_Driver_Assi_SET_DrAssi_M_RESP | `11 92 ?? 91` | 0x06 | 🟡 code | stock USM\$ table DriverAssist; the EV6 firmware answers its request (0x1106) in emulation with 15 bytes |
| USM_Driver_Assi_SET_Warn_M_RESP | `11 92 ?? 91` | 0x07 | 🟡 code | stock USM\$ table Warning; the EV6 firmware answers its request (0x1107) in emulation with 15 bytes |
| USM_Driver_Assi_SET_Safety_M_RESP | `11 92 ?? 91` | 0x08 | 🟡 code | stock USM\$ table Safety; the EV6 firmware answers its request (0x1108) in emulation with 35 bytes |
| USM_DrTk_SET_M_RESP | `11 92 ?? 91` | 0x09 | 🟡 code | stock USM\$ table Door; the EV6 firmware answers its request (0x1109) in emulation with 22 bytes |
| USM_Cluster_SET_Service_M_RESP | `11 92 ?? 91` | 0x0a | 🟡 code | stock USM\$ table ClusterService; the EV6 firmware answers its request (0x110a) in emulation with 12 bytes |
| USM_Cluster_SET_Content_Vol_M_RESP | `11 92 ?? 91` | 0x0c | 🟡 code | stock USM\$ table ClusterContent; the EV6 firmware answers its request (0x110c) in emulation with 12 bytes |
| USM_Light_SET_Lamp_M_RESP | `11 92 ?? 91` | 0x0d | 🟡 code | stock USM\$ table Lights; the EV6 firmware answers its request (0x110d) in emulation with 15 bytes |
| USM_Convenience_SET_ETC_M_RESP | `11 92 ?? 91` | 0x0f | 🟡 code | stock USM\$ table ConvenienceEtc; the EV6 firmware answers its request (0x110f) in emulation with 18 bytes |
| USM_Pwr_Folding_M_RESP | `11 92 ?? 91` | 0x1a | 🟡 code | stock USM\$ table PowerFoldingSeat; the EV6 firmware answers its request (0x111a) in emulation with 23 bytes |
| USM_Eco_Vehicle_M_RESP | `11 92 ?? 91` | 0x1b | 🟡 code | stock USM\$ table EcoVehicle; the EV6 firmware answers its request (0x111b) in emulation with 20 bytes |
| USM_RearSeat_H_M_RESP | `11 92 ?? 91` | 0x1c | 🟡 code | stock USM\$ table RearSeatHeat; the EV6 firmware answers its request (0x111c) in emulation with 7 bytes |
| USM_HealthCare_M_RESP | `11 92 ?? 91` | 0x20 | 🟡 code | stock USM\$ table HealthCare; the EV6 firmware answers its request (0x1120) in emulation with 4 bytes |
| USM_SmartIMS20_M_RESP | `11 92 ?? 91` | 0x21 | 🟡 code | stock USM\$ table SmartIMS20; the EV6 firmware answers its request (0x1121) in emulation with 7 bytes |
| USM_Seat_ETC_M_RESP | `11 92 ?? 91` | 0x22 | 🟡 code | stock USM\$ table SeatETC; the EV6 firmware answers its request (0x1122) in emulation with 3 bytes |
| USM_HUD_SET_ETC_M_RESP | `11 92 ?? 91` | 0x23 | 🟡 code | stock USM\$ table HUDEtc; the EV6 firmware answers its request (0x1123) in emulation with 7 bytes |
| USM_CLU_SET_ETC_M_RESP | `11 92 ?? 91` | 0x24 | 🟡 code | stock USM\$ table ClusterETC; the EV6 firmware answers its request (0x1124) in emulation with 6 bytes |
| USM_DrTk_SET_ETC_M_RESP | `11 92 ?? 91` | 0x25 | 🟡 code | stock USM\$ table DoorETC; the EV6 firmware answers its request (0x1125) in emulation with 3 bytes |
| USM_SWRC_SET_M_RESP | `11 92 ?? 91` | 0x27 | 🟡 code | stock USM\$ table SWRC; the EV6 firmware answers its request (0x1127) in emulation with 5 bytes |
| USM_Front_Seat_Heat_SET_M_RESP | `11 92 ?? 91` | 0x28 | 🟡 code | stock USM\$ table FrontSeatHeat; the EV6 firmware answers its request (0x1128) in emulation with 5 bytes |
| USM_All_Seat_Moving_SET_M_RESP | `11 92 ?? 91` | 0x29 | 🟡 code | stock USM\$ table AllSeatMoving; the EV6 firmware answers its request (0x1129) in emulation with 14 bytes |
| USM_CMS_SET_M_RESP | `11 92 ?? 91` | 0x2a | 🟡 code | stock USM\$ table CameraMonitorSystem; the EV6 firmware answers its request (0x112a) in emulation with 8 bytes |
| USM_Convenience_SET_ETC_ADD_M_RESP | `11 92 ?? 91` | 0x2b | 🟡 code | stock USM\$ table ConvenienceEtcAdd; the EV6 firmware answers its request (0x112b) in emulation with 5 bytes |
| USM_Clu_Right_Gauge_M_RESP | `11 92 ?? 91` | 0x2c | 🟡 code | stock USM\$ table ClusterRightGauge; the EV6 firmware answers its request (0x112c) in emulation with 14 bytes |
| USM_Body_Type_M_RESP | `11 92 ?? 91` | 0x2d | 🟡 code | stock USM\$ table BodyType; the EV6 firmware answers its request (0x112d) in emulation with 2 bytes |
| USM_ERGO_M_RESP | `11 92 ?? 91` | 0x2e | 🟡 code | stock USM\$ table Ergo; the EV6 firmware answers its request (0x112e) in emulation with 9 bytes |
| USM_Seat_2nd_Reg_L_M_RESP | `11 92 ?? 91` | 0x2f | 🟡 code | stock USM\$ table SEATBACKRECLINE_RLPSU; the EV6 firmware answers its request (0x112f) in emulation with 10 bytes |
| USM_Seat_2nd_Reg_R_M_RESP | `11 92 ?? 91` | 0x30 | 🟡 code | stock USM\$ table SEATBACKRECLINE_RRPSU; the EV6 firmware answers its request (0x1130) in emulation with 10 bytes |
| USM_Eco_Vehicle_ETC_M_RESP | `11 92 ?? 91` | 0x31 | 🟡 code | stock USM\$ table EcoVehicleETC; the EV6 firmware answers its request (0x1131) in emulation with 3 bytes |
| USM_TOWMODE_M_RESP | `11 92 ?? 91` | 0x33 | 🟡 code | stock USM\$ table TOWMODE; the EV6 firmware answers its request (0x1133) in emulation with 2 bytes |
| USM_Convenience_SET_Ventilated_M_RESP | `11 92 ?? 91` | 0x0e | 🟡 code | stock USM\$ table ConvenienceVentilate; the EV6 firmware answers its request (0x110e) in emulation with 10 bytes; ids 2 and 3 only, not 1..N, and the reply is longer than max id + 1 |
| USM_Driver_Assi_SET_ETC_M_RESP (with item 17) | `11 92 ?? 91` | 0x26 | 🟡 code | stock USMService.onEvent (0x9126) reads item n at byte n through 17; a firmware that sends the 18th byte carries BLINDSPOTSAFETYWARNINGSOUND |
| USM_Driver_Assi_SET_ETC_M_RESP | `11 92 ?? 91` | 0x26 | 🟡 code | stock USM\$ table DriverAssistETC; the EV6 firmware answers its request (0x1126) in emulation with 17 bytes; ids 1-4 and 6-17 (no 5); this firmware stops at byte 16, so id 17 BLINDSPOTSAFETYWARNINGSOUND is only in the 18-byte form above |
| USM_DIGITALKEY_2nd_M_RESP | `11 92 ?? 91` | 0x34 | 🟡 code | stock USM\$ table DigitalKeyInfo2; the EV6 firmware answers its request (0x1134) in emulation with 10 bytes; item 6 NFCCARD1_SERIAL is a string, probably bytes 6-9, unread |
| USM_Dual_Light_SET_LAMP_M_RESP | `11 92 ?? 91` | 0x35 | 🟡 code | stock USMService.onEvent (0x9135): no item byte, three big-endian u16 colours then four bytes, the same layout whether byte 0 is 0xfa or not; the set (0x1135) is 9 bytes, type then three u16 with 0x0200 meaning unchanged, type 0xfa all; the EV6 firmware answers request 0x1135 in emulation with 10 bytes, the colours 0x0200 (unchanged) |
| USM_HUD_SET_ON_OFF_M_RESP | `11 92 ?? 91` | 0x01 | 🟡 code | no stock table; the EV6 firmware answers its request (0x1101) in emulation with 3 bytes |
| USM_Driver_Assi_SET_SCC_M_RESP | `11 92 ?? 91` | 0x05 | 🟡 code | no stock table; the EV6 firmware answers its request (0x1105) in emulation with 1 bytes; 0xfa when unset |
| USM_Cluster_SET_ENG_Reset_M_RESP | `11 92 ?? 91` | 0x0b | 🟡 code | no stock table; the EV6 firmware answers its request (0x110b) in emulation with 2 bytes |
| USM_Reset_USM_SETTING_M_RESP | `11 92 ?? 91` | 0x10 | 🟡 code | no stock table; the EV6 firmware answers its request (0x1110) in emulation with 1 bytes |
| USM_UserProfile_ALL_NFC_0_M_RESP | `11 92 ?? 91` | 0x13 | 🟡 code | stock USMService.onEvent, byte-to-field pairing from the odex iput-quick field offsets, resolved against USMService's field layout; bytes 4-9 are the NFC BD address as hex; the EV6 firmware answers request 0x1113 in emulation with 14 bytes; stock name is USM_UserProfile_ALL_NFC_0_M_REQ although it is micom to SoC |
| USM_UserProfile_ALL_NFC_1_M_RESP | `11 92 ?? 91` | 0x14 | 🟡 code | stock USMService.onEvent, byte-to-field pairing from the odex iput-quick field offsets, resolved against USMService's field layout; bytes 2-7 (strUserProfile_PhoneNumberOnWPC) are a number the SoC formats as hex (%06X of bytes 2-4, %X of bytes 5-7, each little-endian), shown as two halves; the EV6 firmware answers request 0x1114 in emulation with 10 bytes; stock name is USM_UserProfile_ALL_NFC_1_M_REQ although it is micom to SoC |
| USM_DigitalKey_Info_M_RESP | `11 92 ?? 91` | 0x1e | 🟡 code | stock USMService.onEvent: Item 1-6 (or 0xfa for all) says which of Manufacturer (byte 1), VendorCode (bytes 2-4), Serial (bytes 5-8), Year, Month, Date the reply carries, each big-endian at its own offset; the string fields are the stock hex of those bytes; the field per offset is from the odex iput-quick offsets resolved against USMService's field layout (VendorCode precedes Serial); the EV6 firmware answers request 0x111e in emulation with 14 bytes |
| USM_UserProfile_Rx_NFC_2_M_RESP | `11 92 ?? 91` | 0x1f | 🟡 code | stock USMService.onEvent: all 8 bytes are UserProfile PhoneNumber, little-endian, which the SoC formats as hex (%08X of bytes 0-3, then %X of bytes 4-7), shown as two halves; the stock's %X drops leading zeros, these halves keep them; the EV6 firmware answers request 0x111f in emulation with 8 bytes |
| DATC_Clu_OutTempC | `43 c2 00 c3` | 0x01 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 1 (func 0xc301); the EV6 firmware sends it in emulation when CAN 0x226 byte 3 bits 0..7 changes; other builds: DE_22_E CAN 0x1DF byte 0 bits 0..7; TM_PE_H CAN 0x1DF byte 0 bits 0..7; MQ4_22_P CAN 0x1DF byte 0 bits 0..7; SK3_22_E CAN 0x1DF byte 0 bits 0..7 |
| DATC_AutoDefogBlink | `43 c2 00 c3` | 0x14 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 20 (func 0xc314); the DE_22_E firmware sends it in emulation when CAN 0x132 byte 5 bits 0..1 changes; same source in TM_PE_H, SK3_22_E |
| DATC_AirCleaningSystemStatus | `43 c2 00 c3` | 0x1a | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 26 (func 0xc31a); the MQ4_22_P firmware sends it in emulation when CAN 0x32D byte 3 bits 0..1 changes |
| DATC_SelfDiagDisp | `43 c2 00 c3` | 0x21 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 33 (func 0xc321); the EV6 firmware sends it in emulation when CAN 0x384 byte 5 bits 0..7 changes; other builds: DE_22_E CAN 0x133 byte 1 bits 0..7; TM_PE_H CAN 0x133 byte 1 bits 0..7; SK3_22_E CAN 0x133 byte 1 bits 0..7 |
| DATC_DiagMode | `43 c2 00 c3` | 0x22 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 34 (func 0xc322); the DE_22_E firmware sends it in emulation when CAN 0x133 byte 0 bits 0..1 changes; same source in TM_PE_H, SK3_22_E |
| DATC_Variant | `43 c2 00 c3` | 0x26 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 38 (func 0xc326); the DE_22_E firmware sends it in emulation when CAN 0x133 byte 7 bits 0..7 changes; same source in TM_PE_H, SK3_22_E |
| CF_DATC_Option1 | `43 c2 00 c3` | 0x30 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 48 (func 0xc330); the DE_22_E firmware sends it in emulation when CAN 0x135 byte 4 bits 0..7 changes; same source in TM_PE_H, SK3_22_E |
| CF_DATC_Option3 | `43 c2 00 c3` | 0x39 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 57 (func 0xc339); the DE_22_E firmware sends it in emulation when CAN 0x135 byte 6 bits 0..7 changes; same source in TM_PE_H |
| Drive mode data | `system_rx` | 0x40 | 🟡 code | stock SystemService SYS_DRIVE_MODE_DATA_M_RESP 0x8140 -> NModeHandler.updateDriveModeData: Device on status and Fault status are 16 flags each, the first in the top bit; feedback 0-15 one nibble each, high nibble first; byte 16 RevIndication and 17 DriveMode2Type when sent. No value names in the stock code |
| DATC seat and wheel heat status | `system_rx` | 0x55 | 🟡 code | stock SystemService SYS_DATC_SEAT_WHEEL_TEMP_STATUS_M_RESP 0x8155 -> onDATCSeatWheelTempStatusChanged; VehicleSetting keeps it as persist.sys.seatWheelHeat |
| Rheostat step | `system_rx` | 0x79 | 🟡 code | stock SystemService SYS_RHEOSTAT_STEP_INFO_M 0x8179 -> broadcast RHEOSTAT_STEP_CHANGED (extra RHEOSTAT_STEP) |
| Additional drive mode status | `system_rx` | 0x81 | 🟡 code | stock SystemService SYS_ADD_DRIVE_MODE_STATUS_M_RESP 0x8181 -> broadcast ADDITIONAL_DRIVEMODE_STATUS; VehicleSetting reads byte 0 only, as BrakePedalModeValue |
| MKBD illumination | `system_rx` | 0x85 | 🟡 code | stock SystemService SYS_MKBD_ILLUMISTATE 0x8185 -> broadcast com.mobis.action.MKBD_ILLUMISTATE |
| screensaver-status | `system_tx` | 0x49 | 🟡 code | stock SystemService.sendScreenSaverStatus: sendPacket(0x8a, 1, 0x0149, [status]) |
| beep-volume | `audio_tx` | 0x23 | 🟡 code | stock MicomAudioService AUDIO_SET_BEEP_VOLUME_C 0x0223 [level], from sendVolumeCommandToMicom, startAudioImplDSP and setRearSleepMode |
| fsoc-check-request | `system_tx` | 0x59 | 🟡 code | stock SystemService.requestFSOCCheck: sendPacket(0x8a, 1, 0x0159), a binder call from TAppService's provisioning; answered by FSOC check result (0x8159) |
| beep | `audio_tx` | 0x0c | 🟡 code | stock MicomAudioService.beep: AUDIO_SET_BEEP_C 0x020c on each UI or key beep (type 5 sends 0x0235 instead); no answer |
| Status flag | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService status-flag setter; seen live as 57 00 NN |
| Charge time estimate, DC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x0e QC_REM_TIME: a DC fast charge's time to full, while not charging; 10-41 seen |
| Charge time estimate, AC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x13 SC_REM_TIME_EVSE_PHEV, an EV's NOT_CHAR_EVSE_REM_TIME (CAN DB generation > 0): a wallbox's time to full, while not charging; 20-220 seen, rising as the charge fell |
| Charge time estimate, DC custom | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x61 VCRM_QCHCHRGRMNTIMEVALCUSTOM: DC time to full at the custom charge power |
| Charge limit, AC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x21 SOC_SC_CHG (TARGET_SOC_SLOW): x0.5 % from the set side's pct / 0.5; never seen |
| Charge limit, DC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x22 SOC_QC_CHG (TARGET_SOC_QUICK): x0.5 % from the set side's pct / 0.5; never seen |
| Battery conditioning failure | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x79 BMS_BATTCONDFAILPOPUP (HEVFlag 0x73); never seen |
| VCU ready | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x2c VCU_RDY (HEVFlag 45); never seen; stock under QEMU with micom-fake: the range appears once it is 1 |
| AC charging current | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x51 OBC_CHGINCURRMODSTA, getInCurrModeValue(v, true); never seen |
| V2L discharge limit | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x50 CHRG_V2XDISCHRGLIMSOCVAL_SYNC; never seen |
| Range at charge limit, AC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x1f SOC_DTE_SC_CHG (DTE_SLOW_CHARGER_SOC); 406-414 seen |
| Range at charge limit, DC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x20 SOC_DTE_QC_CHG (DTE_QUICK_CHARGER_SOC) |
| Trip energy | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x5e XEV_BATPWRSUM_KWH: the battery energy used; x0.1 kWh is a fit (20 -> 360 while the pack's energy fell 33 kWh), medium confidence |
| Average efficiency | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x06 CLU_AVGFCL (AVG_FCI): 0-0x3ff; x0.1, per kWh in the unit item 0x05 gives (km or mi), is a guess, medium confidence; 31-41 seen |
| HEV status (full) | `0c 88 ?? 8c` | 0x01 | 🟡 code | HEVService DATA_M_RESP as below, and [0x8d] into EV_BATTERYCONDITIONING (len >= 0x8e), [0xb6] into BMS_BATTCONDFAILPOPUP |
| EV power block | `0c 88 ?? 8c` | 0x5c | 🟡 code | HEVService setHEVStatusValue calls |
| Departure timers | `0c 88 ?? 8c` | 0x55 | 🟡 code | HEVService G3CAN_VCU_04_1_M (func 0x8c55, gen > 0); 0 in all 43k frames of a 2026-11 capture (nothing set) |
| CR_CLU_TOTALDTEDISP | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x02 CR_CLU_TOTALDTEDISP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 4 bits 0..7; CAN 0x226 byte 5 bits 0..3 changes |
| CLU_TRIPUNIT | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x03 CLU_TRIPUNIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 5 bits 4..5 changes |
| CLU_AVGFCU | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x05 CLU_AVGFCU (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 7 bits 0..1 changes |
| CLU_TERMAVGSYNC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x07 CLU_TERMAVGSYNC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 4 bits 6..7 changes |
| CLU_TERMAVGFCI | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x08 CLU_TERMAVGFCI (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 5 bits 2..7; CAN 0x2FF byte 6 bits 2..3 changes |
| MM_CR_CLU_SOC_SEG | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x0c MM_CR_CLU_SOC_SEG (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x474 byte 7 bits 1..5 changes |
| DATC_EV_SCNDISP | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x0d DATC_EV_SCNDISP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x384 byte 4 bits 2..2 changes |
| SC_REM_TIME_120V | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x0f SC_REM_TIME_120V (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x1F7 byte 2 bits 0..7; CAN 0x1F7 byte 3 bits 0..7 changes |
| AVG_FCL_DR_INFO_RESET | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x15 AVG_FCL_DR_INFO_RESET (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 0..1 changes |
| AVG_FCL_DR_INFO | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x16 AVG_FCL_DR_INFO (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 4..7; CAN 0x2FF byte 4 bits 4..5 changes |
| DISPLAY_SOC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x18 DISPLAY_SOC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FC byte 7 bits 0..7 changes |
| STD_CHA_120V | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x1a STD_CHA_120V (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x326 byte 3 bits 0..1 changes |
| CHG_STS | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x1c CHG_STS (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x326 byte 4 bits 0..1 changes |
| BMS_FST_CHA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x27 BMS_FST_CHA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 0 bits 4..5 changes |
| FST_EVSE_FIT_ALARM | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x28 FST_EVSE_FIT_ALARM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 0 bits 2..3 changes |
| EV_RDY | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x2b EV_RDY (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x36 byte 3 bits 4..5 changes |
| AVG_FCI_DIGIT | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x2e AVG_FCI_DIGIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 5 bits 0..1 changes |
| DRIVE_INFO_DIGIT | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x2f DRIVE_INFO_DIGIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 2..3 changes |
| ENERGYMAP_1000MS | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x30 ENERGYMAP_1000MS (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 4 bits 0..7; CAN 0x25C byte 5 bits 0..7 changes |
| BMS_EVENERGYCAPA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x34 BMS_EVENERGYCAPA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x331 byte 6 bits 0..7; CAN 0x331 byte 7 bits 0..7 changes; 2 Wh a step per projection.ev-routing (github.com/xwtk/projection.ev-routing, from Open-HMG's: 38700 on a 2022 Ioniq 5 USA = 77.4 kWh; it reads HEVFlag 0x35), and the full HEV status frame (item 0x01) in our tests carries 0x972c = 38700 at an offset we do not decode, which fits an EV6 pack of 77.4 kWh |
| CF_LDC_12VCharge | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x3a CF_LDC_12VCharge (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x256 byte 3 bits 4..5 changes |
| VCMS_RDY | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x3b VCMS_RDY (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30B byte 4 bits 2..3 changes |
| VCMS_CHGSTOPALARM | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x3c VCMS_CHGSTOPALARM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30B byte 7 bits 6..7 changes |
| VCMS_CHGALARM_STA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x3e VCMS_CHGALARM_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30D byte 7 bits 0..3 changes |
| VCMS_CHGALARM_SUBCODE | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x3f VCMS_CHGALARM_SUBCODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30D byte 7 bits 4..7 changes |
| OBC_SYSRDY_STA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x40 OBC_SYSRDY_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2E6 byte 3 bits 0..1 changes |
| VCU_AVNDTEONCALCSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x41 VCU_AVNDTEONCALCSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B7 byte 1 bits 3..4 changes |
| VCU_DTEOFFDISPSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x42 VCU_DTEOFFDISPSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B6 byte 4 bits 0..1 changes |
| VCU_LOWSOCALERTSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x43 VCU_LOWSOCALERTSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B6 byte 4 bits 2..4 changes |
| VCMS_V2LMODE | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x4e VCMS_V2LMODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 4 bits 5..7 changes |
| VCMS_V2GMODE | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x4f VCMS_V2GMODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 4 bits 2..4 changes |
| VCU_DTENAVIROUTEVAL | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x53 VCU_DTENAVIROUTEVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B7 byte 2 bits 0..7; CAN 0x2B7 byte 3 bits 0..1 changes |
| VCU_FATCPWRUSEVAL | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x54 VCU_FATCPWRUSEVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x37 byte 0 bits 0..7 changes |
| VCMS_CHRGINLETTYP | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x56 VCMS_CHRGINLETTYP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 3 bits 0..7 changes |
| VCU_UTILMODWRNMSGSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x59 VCU_UTILMODWRNMSGSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2AE byte 4 bits 4..5 changes |
| MCU_MG1INVTCTRLRDYSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x5c MCU_MG1INVTCTRLRDYSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x10B byte 7 bits 0..1 changes |
| MCU_MG2INVTRDYSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x5d MCU_MG2INVTRDYSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x121 byte 7 bits 0..1 changes |
| MCU_MG1GENPOWER_WH | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x5f MCU_MG1GENPOWER_WH (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x397 byte 4 bits 0..7; CAN 0x397 byte 5 bits 0..7 changes |
| MCU_MG2GENPOWER_WH | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x60 MCU_MG2GENPOWER_WH (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2EC byte 4 bits 0..7; CAN 0x2EC byte 5 bits 0..7 changes |
| VCU_MXPWR_MDSTA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x68 VCU_MXPWR_MDSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 0..1 changes |
| VCU_MXPWR_MDSEGVAL | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x69 VCU_MXPWR_MDSEGVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 2..6 changes |
| VCU_MXPWR_MDOSD | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x6a VCU_MXPWR_MDOSD (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 7..7 changes |
| VCRM_QCKCHRGPWR_CUSTOM | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x6b VCRM_QCKCHRGPWR_CUSTOM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x1F9 byte 4 bits 2..7 changes |
| MCU_MG1MOTMXPWR_SPEC | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x6c MCU_MG1MOTMXPWR_SPEC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x253 byte 6 bits 2..7 changes |
| BMS_HV_BATT_AUTO_DCH_OP_STA | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x74 BMS_HV_BATT_AUTO_DCH_OP_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x237 byte 4 bits 4..5 changes |
| ODOMETER | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x1e ODOMETER (HEV\$SignalID): id, then a 24-bit value; the EV6 firmware sends it in emulation when CAN 0x227 byte 1 bits 0..7; CAN 0x227 byte 2 bits 0..7; CAN 0x227 byte 3 bits 0..7 changes |
| CCM_CERT_PCID1 | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x64 CCM_CERT_PCID1 (HEV\$SignalID): id, then a 24-bit value; the EV6 firmware sends it in emulation when CAN 0x357 byte 5 bits 0..7; CAN 0x357 byte 6 bits 0..7; CAN 0x357 byte 7 bits 0..7 changes |
| CLU_EVDTEDISP | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x00 CLU_EVDTEDISP (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x1D1 byte 0 bits 0; CAN 0x1D1 byte 1 bits 0..7 changes |
| HCU_MOTGENPWR | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x09 HCU_MOTGENPWR (HEV\$SignalID); the TM_PE_H V003.205 firmware sends it in emulation when CAN 0x163 byte 0 bits 0..5 changes |
| SC_REM_TIME_ICCB_DOM | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x10 SC_REM_TIME_ICCB_DOM (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x1F8 byte 2 bits 0..7; CAN 0x1F8 byte 1 bits 0..7 changes; also seen in DE_22_E, MQ4_22_P, SK3_22_E |
| SC_REM_TIME_ICCB_EURO | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x11 SC_REM_TIME_ICCB_EURO (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x1F8 byte 4 bits 0..7; CAN 0x1F8 byte 3 bits 0..7 changes; also seen in DE_22_E, MQ4_22_P, SK3_22_E |
| SC_REM_TIME_EVSE_EV | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x12 SC_REM_TIME_EVSE_EV (HEV\$SignalID); the DE_22_E V002.205 firmware sends it in emulation when CAN 0x55E byte 6 bits 0..7; CAN 0x55E byte 7 bits 0..7 changes; also seen in SK3_22_E |
| HEV_RDY | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x19 HEV_RDY (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x5C8 byte 0 bits 0..1 changes |
| TGSOC_GPSCHG | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x31 TGSOC_GPSCHG (HEV\$SignalID); the SK3_22_E V002.205 firmware sends it in emulation when CAN 0x55D byte 7 bits 0..7 changes |
| CF_HCU_RDY | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x36 CF_HCU_RDY (HEV\$SignalID); the TM_PE_H V003.205 firmware sends it in emulation when CAN 0x550 byte 3 bits 0 changes |
| CR_SDC_TOTPWRGEN | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x38 CR_SDC_TOTPWRGEN (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x28C byte 6 bits 0..7; CAN 0x28C byte 5 bits 0..7; CAN 0x28C byte 4 bits 0..7 changes |
| CF_SDC_INST | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x39 CF_SDC_INST (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x28C byte 3 bits 0..1 changes |
| OBC_CHRGINLETTYP | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x55 OBC_CHRGINLETTYP (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x575 byte 7 bits 0..7 changes |
| VCU_LOWSOCDISPPCVal | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x62 VCU_LOWSOCDISPPCVal (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x2B9 byte 0 bits 0..3 changes |
| CCM_CERT_PCID2 | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x65 CCM_CERT_PCID2 (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x358 byte 7 bits 0..7; CAN 0x358 byte 6 bits 0..7; CAN 0x358 byte 5 bits 0..7; CAN 0x358 byte 4 bits 0..7; CAN 0x358 byte 3 bits 0..7; CAN 0x358 byte 2 bits 0..7; CAN 0x358 byte 1 bits 0..7; CAN 0x358 byte 0 bits 0..7 changes |
| CCM_CERT_PCID3 | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x66 CCM_CERT_PCID3 (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x359 byte 6 bits 0..7; CAN 0x359 byte 5 bits 0..7; CAN 0x359 byte 4 bits 0..7; CAN 0x359 byte 3 bits 0..7; CAN 0x359 byte 2 bits 0..7; CAN 0x359 byte 1 bits 0..7; CAN 0x359 byte 0 bits 0..7 changes |
| CCM_PCIDDISP_OPT | `0c 88 ?? 8c` | 0x02 | 🟡 code | HEVService item 0x67 CCM_PCIDDISP_OPT (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x359 byte 7 bits 0..1 changes |
| tmu-aircon-ctrl | `tmu_tx` | 0x03 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_AIRCONCTR; remote climate on: 1 (requestImmediatelyAirCon)); not seen from a car |
| tmu-aircon-temp-mode | `tmu_tx` | 0x04 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TEMPMD; payload not decoded); not seen from a car |
| tmu-aircon-temp-set | `tmu_tx` | 0x05 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TEMPSET; payload not decoded (stock converts the setpoint, getConvertTempToSubMicom)); not seen from a car |
| tmu-defrost-ctrl | `tmu_tx` | 0x06 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_DEFROSTCTR; 1 with the remote climate when defrost is asked); not seen from a car |
| tmu-charge-ctrl | `tmu_tx` | 0x08 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_CHARGECTR; 1 starts, 0 stops the immediate charge); not seen from a car |
| tmu-immediate-charge-mode | `tmu_tx` | 0x09 | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IMMECHAR_MODE; 1 or 0); not seen from a car |
| tmu-immediate-charge-soc | `tmu_tx` | 0x0a | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IMMECHAR_DATA; target SOC (convertSoc_CenterToMicom)); not seen from a car |
| tmu-ig3-relay | `tmu_tx` | 0x0b | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IG3RLY; payload is the caller's argument); not seen from a car |
| tmu-ready | `tmu_tx` | 0x0c | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TMU_RDY); not seen from a car |
| tmu-charge-cancel | `tmu_tx` | 0x0d | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_CHAR_CANCEL; 0 or 1); not seen from a car |
| tmu-fail-confirmed | `tmu_tx` | 0x0e | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_FAIL_CONFIRMED); not seen from a car |
| tmu-aircon-cancel | `tmu_tx` | 0x0f | 🟡 code | stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_AIRCONCTR_CANCEL; sent with 0 before the climate start); not seen from a car |
| usm-hud-set-disp-ctrl | `usm_tx` | 0x02 | 🟡 code | stock USMService (USM_HUD_SET_Disp_Ctrl_C_REQ); items in the group's enum; not seen from a car |
| usm-hud-set-content-selection | `usm_tx` | 0x03 | 🟡 code | stock USMService (USM_HUD_SET_Content_Selection_C_REQ); items in the group's enum; not seen from a car |
| usm-hud-set-speed-odometer | `usm_tx` | 0x04 | 🟡 code | stock USMService (USM_HUD_SET_Speed_Odometer_C_REQ); items in the group's enum; not seen from a car |
| usm-driver-assi-set-drassi | `usm_tx` | 0x06 | 🟡 code | stock USMService (USM_Driver_Assi_SET_DrAssi_C_REQ); items in the group's enum; not seen from a car |
| usm-driver-assi-set-warn | `usm_tx` | 0x07 | 🟡 code | stock USMService (USM_Driver_Assi_SET_Warn_C_REQ); items in the group's enum; not seen from a car |
| usm-driver-assi-set-safety | `usm_tx` | 0x08 | 🟡 code | stock USMService (USM_Driver_Assi_SET_Safety_C_REQ); items in the group's enum; not seen from a car |
| usm-convenience-set-ventilated | `usm_tx` | 0x0e | 🟡 code | stock USMService (USM_Convenience_SET_Ventilated_C_REQ); items in the group's enum; not seen from a car |
| usm-convenience-set-etc | `usm_tx` | 0x0f | 🟡 code | stock USMService (USM_Convenience_SET_ETC_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 8 (Recirculate Air on entering tunnels) was toggled in the stock UI, 2 then 1 (1 off), and got no USM_Convenience_SET_ETC_M_RESP; each 1 was followed by a cluster_tx cmd 0x1a frame (00 00 20, 5 zero bytes), seen only then; replaying item 8 from micom-tap got no reply and no 0x1a frame, and the menu did not move: the micom does not apply it, so the setting is the SoC's |
| usm-userprofile-setting | `usm_tx` | 0x15 | 🟡 code | stock USMService (USM_UserProfile_Setting_C); items in the group's enum; not seen from a car |
| usm-pwr-folding | `usm_tx` | 0x1a | 🟡 code | stock USMService (USM_Pwr_Folding_C_REQ); items in the group's enum; not seen from a car |
| usm-eco-vehicle | `usm_tx` | 0x1b | 🟡 code | stock USMService (USM_Eco_Vehicle_C_REQ); not seen from a car. Stock TAppEV3: connector lock mode (item 5) 2 always, 1 while charging, 3 do not lock; smart regeneration (4) toggles 1/2, which is on is unproven; tow weight (0xb) also has a second setter, usm-towmode item 0, and which one the EV6 honours is unknown |
| usm-rearseat-h | `usm_tx` | 0x1c | 🟡 code | stock USMService (USM_RearSeat_H_C_REQ); items in the group's enum; not seen from a car |
| usm-healthcare | `usm_tx` | 0x20 | 🟡 code | stock USMService (USM_HealthCare_C_REQ); items in the group's enum; not seen from a car |
| usm-smartims20 | `usm_tx` | 0x21 | 🟡 code | stock USMService (USM_SmartIMS20_C_REQ); items in the group's enum; not seen from a car |
| usm-hud-set-etc | `usm_tx` | 0x23 | 🟡 code | stock USMService (USM_HUD_SET_ETC_C_REQ); items in the group's enum; not seen from a car |
| usm-driver-assi-set-etc | `usm_tx` | 0x26 | 🟡 code | stock USMService (USM_Driver_Assi_SET_ETC_C_REQ); items in the group's enum; not seen from a car |
| usm-swrc-set | `usm_tx` | 0x27 | 🟡 code | stock USMService (USM_SWRC_SET_C_REQ); items in the group's enum; not seen from a car |
| usm-all-seat-moving-set | `usm_tx` | 0x29 | 🟡 code | stock USMService (USM_All_Seat_Moving_SET_C_REQ); items in the group's enum; not seen from a car |
| usm-cms-set | `usm_tx` | 0x2a | 🟡 code | stock USMService (USM_CMS_SET_C_REQ); items in the group's enum; not seen from a car |
| usm-clu-right-gauge | `usm_tx` | 0x2c | 🟡 code | stock USMService (USM_Clu_Right_Gauge_C_REQ); items in the group's enum; not seen from a car |
| usm-ergo | `usm_tx` | 0x2e | 🟡 code | stock USMService (USM_ERGO_C_REQ); items in the group's enum; not seen from a car |
| usm-seat-2nd-reg-l | `usm_tx` | 0x2f | 🟡 code | stock USMService (USM_Seat_2nd_Reg_L_C_REQ); items in the group's enum; not seen from a car |
| usm-seat-2nd-reg-r | `usm_tx` | 0x30 | 🟡 code | stock USMService (USM_Seat_2nd_Reg_R_C_REQ); items in the group's enum; not seen from a car |
| usm-eco-vehicle-etc | `usm_tx` | 0x31 | 🟡 code | stock USMService (USM_Eco_Vehicle_ETC_C_REQ); not seen from a car. Items 0 and 1 (deceleration, link to route) are numbered 1 and 2 in stock's table and readbacks: send what stock sends, confirm by readback |
| usm-towmode | `usm_tx` | 0x33 | 🟡 code | stock USMService (USM_TOWMODE_C_REQ); items in the group's enum; not seen from a car |
| usm-digitalkey-2nd | `usm_tx` | 0x34 | 🟡 code | stock USMService (USM_DIGITALKEY_2nd_C_REQ); items in the group's enum; not seen from a car |
| body-precrank | `body_tx` | 0x07 | 🟡 code | stock BCMService.lockDoor (BODY\$Bcan\$TE_TX_IL ordinal 7, value 1); not seen from a car |
| vr-wheel-heat | `vr_tx` | 0x07 | 🟡 code | stock VRService.set_StrgWhlHeated_Cmd_AVN (UNIVRProtocol TE_TX_IL C_StrgWhlHeatedCmdAVN, ordinal 7; its name table assumed to be the ordinals); stock apps send 1 and 0; not seen from a car |
| EV message timeout info | `hev` | 0x67 | 🟡 code | stock HEVService EV_MSG_TIMEOUT_INFO_M 0x8c67: 1 = HEVTimeOutStatus TIMEOUT_ON for items 0x19 (always), 0x40 (EV), 0xb and 0x9 (PHEV); via emulation: f0 while the source frames are missing |
| frequent-signal-request | `hev_tx` | 0x5c | 🟡 code | stock HEVService.requestFrequentlyChangedSignal: sendPacket(0x88, 0x0c, 0x0c5c), every 1 s from startPeriodicProcess while mIsEV and CAN DB generation > 0; answered by EV power block (0x8c5c) |
| tbt-turn | `cluster_tx` | 0x04 | 🟡 code | stock ClusterService\$NaviCluster TBTInfo packer (byte 0 straight from the caller); GPM GpmNaviTBTManager.releaseGuidance; nemesis-report worked example "turn right, 0.3 km" |
| tbt-points | `cluster_tx` | 0x02 | 🟡 code | stock ClusterService\$NaviCluster TBTSubInfo2C packer |
| cluster-sub-info | `cluster_tx` | 0x03 | 🟡 code | stock ClusterService\$NaviCluster TBTSubInfo packer; the captured ack frame |
| nav-operation | `cluster_tx` | 0x11 | 🟡 code | stock ClusterService\$NaviCluster.sendOperationStatus (1 byte), Navigation\$Func OPERATION_STATUS 0x11; GPM claimCluster/onStatus; DiPO u.java claim and release |
| tbt-alive | `cluster_tx` | 0x0e | 🟡 code | stock ClusterService\$NaviCluster.sendAlive (mIsAlive 1/0), Navigation\$Func ALIVE 0x0e |
| cluster-day-night | `cluster_tx` | 0x0f | 🟡 code | stock ClusterService\$NaviCluster.sendDayNight (mIsNight 1/0), Navigation\$Func DAY_NIGHT_STATUS 0x0f |
| cluster-position | `status_tx` | 0x17 | 🟡 code | stock ClusterLocationManager.sendLocationInfo / ClusterService.updatePositionInfo (IL HU_CurPosition), every 1 s with IGN on; the captured frames decode to the unit's position then |
| Schedule settings | `0c 88 ?? 8c` | 0x53 | 🟡 code | HEVService G3CAN_VCU_04_2_M (func 0x8c53); seen 8 times as 00 14 10 02 00 40 00 50 (20:00-16:00, mode 0, climate off) |
| Scheduled charge window | `0c 88 ?? 8c` | 0x54 | 🟡 code | HEVService G3CAN_VCU_04_3_M (func 0x8c54); seen 13 times as 00 01 00 40 ff ff ff 0f (no window) |
| ev-off-peak | `poll_tx` | 0x05 | 🟡 code | stock HEVService.setEconomicChargeTime, mCanDBGenerationInfo >= 2: sendPacket(0x88, 0x0c, 0x0c05, 5 bytes) |
| ev-departures | `poll_tx` | 0x06 | 🟡 code | stock HEVService.setDepartTimeNClimateSet, mCanDBGenerationInfo >= 2: sendPacket(0x88, 0x0c, 0x0c06, 7 bytes); readback G3CAN_VCU_04_1/2/3_M |
| ev-charging-current | `poll_tx` | 0x5b | 🟡 code | stock HEVService.setOBCCurrent (flag 82 = 1): sendPacket(0x88, 0x0c, 0x0c5b, getInCurrModeValue(iccb, false)), 0 after 120 ms; stock under QEMU (micom-fake, 2026-11-12) sends exactly these frames, not seen from a car; the EV6 sent 0x5e instead (ev-charging-current-ready) |
| ev-v2l-limit | `poll_tx` | 0x5a | 🟡 code | stock HEVService: sendPacket(0x88, 0x0c, 0x0c5a, limSoc), 0xff after 120 ms |
| Power state | `system_rx` | 0x08 | 🟡 code | micom firmware FUN_0006ee40; firmware emulation, ACC off to state 0 |
| Power state (ACC on) | `system_rx` | 0x08 | 🟡 code | firmware emulation: ff 01 8a 01 81 08 00 03 01 05 fb on ACC on |
| ACC edge | `system_rx` | 0x33 | 🟡 code | firmware emulation: 0x8133 [01] on ACC off, [02] on ACC on |
| Vehicle ready | `system_rx` | 0x0b | 🟡 code | stock SYS_ALTERNATE_STATUS_M (0x810b, ALT-L); micom firmware, 0x810b sender (a CAN value, debounced 0.5 s) |
| Charge warning | `system_rx` | 0x0c | 🟡 code | stock SYS_FUELWARNING_STATUS_M (0x810c); micom firmware FUN_00073e46 |
| Illumination | `system_rx` | 0x0d | 🟡 code | stock SystemService/VideoSetupService SYS_ILLUMINATION_STATUS_M; micom firmware 0x810d sender; firmware emulation |
| Boot record (full) | `system_rx` | 0x01 | 🟡 code | stock SystemService InitialCarInfo; 149 bytes, byte 120 = 02 and byte 7 = ca in 2026-11 captures |
| Rheostat level | `system_rx` | 0x45 | 🟡 code | stock SYS_RHEOSTAT_M (func 0x8145) |
| System 0x819B | `system_rx` | 0x9b | 🟡 code | stock battSoc, func 0x819b byte 7 |
| hu-day-night | `system_tx` | 0x90 | 🟡 code | stock SystemService.sendHUDayNightState (sendPacket 0x8a, 1, func 0x0190); micom firmware dispatcher 0x774a2 case 0x90 -> FUN_000d4a3a; stock under QEMU (micom-fake, 2026-11-12): 01 day, 02 night |
| hu-theme | `system_tx` | 0x8f | 🟡 code | stock SystemService.sendGuiThemeType (sendPacket 0x8a, 1, func 0x018f) from VideoSetupService.sendThemeType (USE_ECOGUI_COMMON: uiMode night 4, else 3); micom firmware dispatcher 0x774a2 case 0x8f -> FUN_000d6568; stock under QEMU (micom-fake, 2026-11-12): 04 at micom ready, 03 and 04 as the UI mode went day and night |
| sys-update-reservation | `system_tx` | 0x57 | 🟠 inferred | micom dispatcher cmd 0x57 -> event 0x125; emulated firmware console 2026-11-10 ('SYS_UPDATE_RESERVATION_C : 0x1, 0x20'); stock SystemService.setUpdateReservation sends [on, hours 0..12] |
| sys-download-reservation | `system_tx` | 0x8d | 🟠 inferred | micom dispatcher cmd 0x8d -> event 0x18a; emulated firmware console 2026-11-10 ('SYS_DOWNLOAD_RESERVATION_C : 0x1, 0xFA'); stock setDownloadReservation sends [on, time], and setDownloadReservationWithMinute [on, hour, min] (3 bytes: not modelled, a to_micom message has one length) |
| svm-mode | `system_tx` | 0xfa | 🟠 inferred | stock HKMC_EngineerMode camera.SVM (V015.011): IMicomDataService.sendMicomData(0x8a, 1, 1, 1, 0xfa, [mode]) from the svm_mode list |
| svm-mode-request | `system_tx` | 0xfb | 🟠 inferred | stock HKMC_EngineerMode camera.SVM.onCreate: sendMicomData(0x8a, 1, 1, 1, 0xfb, [0]) right after registering its callback |
| vehicle-interface-on | `system_tx` | 0x3c | 🟠 inferred | stock HKMC_EngineerMode dealermode.VehicleInterface (V015.011): SystemService.setVehicleInterfaceOnOff -> sendPacket(0x8a, 1, 0x013c, [onoff]); reply func 0x813d to onVehicleInterfaceStatus |
| SVM mode | `system_rx` | 0xfb | 🟠 inferred | stock HKMC_EngineerMode camera.SVM\$d.onEvent: data[0] == 2 selects 97.5 MHz, anything else 111.8; the reply to svm-mode-request |
| cpu-variant-save | `system_tx` | 0x94 | 🟠 inferred | stock HKMC_EngineerMode EM_VariantCpuFirst.nv -> EngineeringMode.saveCpuVariantCodeToMicom -> SystemService: sendPacket(0x8a, 1, 0x194, [VE, VF, VG, VI]) (V015.011); VI is setVariantVMemo's value |
| sys-sleep-boot-control | `system_tx` | 0x67 | 🟠 inferred | micom dispatcher cmd 0x67; name tentative (strings in the event consumers). Stock's only sender is the micom serial-log switch (intent seriallog.enable, and at micom ready if persist.sys.seriallog): [00, on] |
| 12 V battery | `body` | 0x14 | 🟡 code | stock BODY Batt_SoC |
| Display 0x880C | `display_rx` | 0x0c | 🟡 code | firmware emulation: 0x080C [00] answered ff 08 8c 01 88 0c 00 02 02 fe |
| Rheostat | `display_rx` | 0x10 | 🟡 code | firmware emulation: 0x0810 [00] answered 14 |
| Display 0x8813 | `display_rx` | 0x13 | 🟡 code | firmware emulation: 0x0813 [00] answered 32 |
| Current brightness | `display_rx` | 0x1b | 🟡 code | stock current brightness request 0x081B and its reply; micom firmware 0x081B handler |
| B-CAN validity | `tele_rx` | 0xc7 | 🟡 code | stock BCMService BCAN_VALID (0x8bc7) |
| Body snapshot | `body` | 0x0c | 🟡 code | stock BCMService ALL_BCM_Resp (0xc40c); never captured |
| Units (USM) | `usm_rx` | 0x11 | 🟡 code | stock USMService Unit_SET (0x9111) |
| backlight | `display_tx` | 0x02 | 🟡 code | firmware emulation: ff 8c 08 01 08 02 00 02 01 73 on, ... 00 72 off; eMIOS0 ch 6 PWM |
| shutdown-ack | `system_tx` | 0x09 | 🟡 code | firmware emulation: 0x0109 [01] ff 8a 01 01 01 09 00 02 01 7e, [02] ... 02 7d; status bits b8, b12 |
| backlight-dim-mode | `display_tx` | 0x01 | 🟡 code | stock MON_SET_DIMMING_MODE_C (0 auto, 1 daylight, 2 night, 3 manual); micom firmware 0x0801 handler; EEPROM trace under emulation |
| backlight-period-level | `display_tx` | 0x07 | 🟡 code | stock dimming brightness [period, level]; micom firmware 0x0807 handler; EEPROM trace under emulation |
| DATC_TempUnit | `climate_panel` | 0x0e | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 14 (func 0xc30e); the EV6 firmware sends it in emulation when CAN 0x382 byte 5 bits 0..1 changes |
| CF_DATC_Option2 | `climate_panel` | 0x31 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 49 (func 0xc331); the EV6 firmware sends it in emulation when CAN 0x3B2 byte 6 bits 0..3 changes |
| DATC_FrontBlwAutoDisp | `climate_panel` | 0x3f | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 63 (func 0xc33f); the EV6 firmware sends it in emulation when CAN 0x384 byte 4 bits 6..7 changes |
| CF_DATC_Option4 | `climate_panel` | 0x44 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 68 (func 0xc344); the EV6 firmware sends it in emulation when CAN 0x3B2 byte 6 bits 4..7 changes |
| DATC_ArClnSmblTyp | `climate_panel` | 0x45 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 69 (func 0xc345); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 6 bits 0..2 changes |
| DATC_ArClnStepClr | `climate_panel` | 0x46 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 70 (func 0xc346); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 5 bits 4..7 changes |
| DATC_ArClnSysOSD | `climate_panel` | 0x47 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 71 (func 0xc347); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 5 bits 0..3 changes |
| DATC_Opt5Typ | `climate_panel` | 0x4b | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 75 (func 0xc34b); the EV6 firmware sends it in emulation when CAN 0x42A byte 5 bits 4..7 changes |
| DATC_ArClnIND | `climate_panel` | 0x53 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 83 (func 0xc353); the EV6 firmware sends it in emulation when CAN 0x383 byte 6 bits 6..7 changes |
| DATC_Type2_NEW | `climate_panel` | 0x55 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 85 (func 0xc355); the EV6 firmware sends it in emulation when CAN 0x34B bytes 6..7 change (payload byte 0 is CAN byte 7) |
| C_SMKTeleEngineRunning | `body` | 0x09 | 🟡 code | stock BODY TE_RX_IL ordinal 9 (func 0xc409); the EV6 firmware sends it in emulation when CAN 0x444 byte 7 bits 0..1 changes; stock HKMC_TAppService treats 1 as a remote (smart key or telematics) engine start running, and uses it with the ignition on and the key not in ACC; other values are not running (it starts at -1, unset) |
| C_BAlarmState | `body` | 0x0a | 🟡 code | stock BODY TE_RX_IL ordinal 10 (func 0xc40a); the EV6 firmware sends it in emulation when CAN 0x3E0 byte 2 bits 0..3 changes |
| C_PanicState | `body` | 0x0b | 🟡 code | stock BODY TE_RX_IL ordinal 11 (func 0xc40b); the EV6 firmware sends it in emulation when CAN 0x3E0 byte 2 bits 6..7 changes |
| C_RrSeatRemindAlarm | `body` | 0x12 | 🟡 code | stock BODY TE_RX_IL ordinal 18 (func 0xc412); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 4 bits 5..6 changes |
| C_DrvSeatHeatOption | `body` | 0x18 | 🟡 code | stock BODY TE_RX_IL ordinal 24 (func 0xc418); the EV6 firmware sends it in emulation when CAN 0x496 byte 0 bits 0..2 changes |
| C_AstSeatHeatOption | `body` | 0x1a | 🟡 code | stock BODY TE_RX_IL ordinal 26 (func 0xc41a); the EV6 firmware sends it in emulation when CAN 0x475 byte 0 bits 0..2 changes |
| C_RLSeatHeatOption | `body` | 0x1c | 🟡 code | stock BODY TE_RX_IL ordinal 28 (func 0xc41c); the EV6 firmware sends it in emulation when CAN 0x438 byte 0 bits 0..2 changes |
| C_RRSeatHeatOption | `body` | 0x1e | 🟡 code | stock BODY TE_RX_IL ordinal 30 (func 0xc41e); the EV6 firmware sends it in emulation when CAN 0x453 byte 0 bits 0..2 changes |
| C_SafetyWDWOpt | `body` | 0x2c | 🟡 code | stock BODY TE_RX_IL ordinal 44 (func 0xc42c); the EV6 firmware sends it in emulation when CAN 0x442 byte 3 bits 6..7 changes |
| C_IMSOption | `body` | 0x2d | 🟡 code | stock BODY TE_RX_IL ordinal 45 (func 0xc42d); the EV6 firmware sends it in emulation when CAN 0x386 byte 1 bits 0..0 changes |
| C_FOBBatteryStatusInfo | `body` | 0x2f | 🟡 code | stock BODY TE_RX_IL ordinal 47 (func 0xc42f); the EV6 firmware sends it in emulation when CAN 0x445 byte 3 bits 0..1 changes; stock HKMC_TAppService reports smartKeyBatteryWarning true for 1, nothing for 3 and false otherwise, so 1 is the fob battery low and 3 not available |
| C_BrakeFluidSw | `body` | 0x30 | 🟡 code | stock BODY TE_RX_IL ordinal 48 (func 0xc430); the EV6 firmware sends it in emulation when CAN 0x411 byte 4 bits 6..7 changes; stock HKMC_TAppService reads it with the same rule as the fob battery: 1 is the warning (breakOilStatus), 3 not available |
| C_DrvWindowOpenState | `body` | 0x31 | 🟡 code | stock BODY TE_RX_IL ordinal 49 (func 0xc431); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 0..1 changes |
| C_AstWindowOpenState | `body` | 0x32 | 🟡 code | stock BODY TE_RX_IL ordinal 50 (func 0xc432); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 2..3 changes |
| C_RLWindowOpenState | `body` | 0x33 | 🟡 code | stock BODY TE_RX_IL ordinal 51 (func 0xc433); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 4..5 changes |
| C_RRWindowOpenState | `body` | 0x34 | 🟡 code | stock BODY TE_RX_IL ordinal 52 (func 0xc434); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 6..7 changes |
| C_StrgWhlHeatingOpt | `body` | 0x3b | 🟡 code | stock BODY TE_RX_IL ordinal 59 (func 0xc43b); the EV6 firmware sends it in emulation when CAN 0x48F byte 4 bits 0..0 changes |
| CCM_Evse_ID1 | `body` | 0x46 | 🟡 code | stock BODY TE_RX_IL ordinal 70 (func 0xc446); the EV6 firmware sends it in emulation when CAN 0x356 bytes 3..7 change (payload byte i is CAN byte 7-i, so little-endian hex reads in CAN order) |
| CCM_Evse_ID2 | `body` | 0x47 | 🟡 code | stock BODY TE_RX_IL ordinal 71 (func 0xc447); the EV6 firmware sends it in emulation when CAN 0x357 bytes 0..4 change (payload byte i is CAN byte 4-i, so little-endian hex reads in CAN order) |
| CDM_HS_OptTyp | `body` | 0x48 | 🟡 code | stock BODY TE_RX_IL ordinal 72 (func 0xc448); the EV6 firmware sends it in emulation when CAN 0x3AA byte 4 bits 6..7 changes |
| CDM_HS_WarnMsg | `body` | 0x4a | 🟡 code | stock BODY TE_RX_IL ordinal 74 (func 0xc44a); the EV6 firmware sends it in emulation when CAN 0x3AA byte 4 bits 4..5 changes |
| ICU_BattAutoCutPreWrng | `body` | 0x4b | 🟡 code | stock BODY TE_RX_IL ordinal 75 (func 0xc44b); the EV6 firmware sends it in emulation when CAN 0x48F byte 4 bits 4..5 changes |
| ICU_BattMngAlert | `body` | 0x4c | 🟡 code | stock BODY TE_RX_IL ordinal 76 (func 0xc44c); the EV6 firmware sends it in emulation when CAN 0x405 byte 6 bits 0..7 changes |
| ROA_RrStRmndAlrm | `body` | 0x4d | 🟡 code | stock BODY TE_RX_IL ordinal 77 (func 0xc44d); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 3 bits 0..2 changes |
| IBU_RrStRmndAlrmSta | `body` | 0x4e | 🟡 code | stock BODY TE_RX_IL ordinal 78 (func 0xc44e); the EV6 firmware sends it in emulation when CAN 0x3E2 byte 5 bits 6..7 changes |
| Warn_ROA_RrStRmndSysSta | `body` | 0x4f | 🟡 code | stock BODY TE_RX_IL ordinal 79 (func 0xc44f); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 3 bits 6..7 changes |
| C_SafetyWDWOpt2 | `body` | 0x55 | 🟡 code | stock BODY TE_RX_IL ordinal 85 (func 0xc455); the EV6 firmware sends it in emulation when CAN 0xFF byte 6 bits 1..3 changes |
| VCMS_ChgPwrDerating | `body` | 0x5a | 🟡 code | stock BODY TE_RX_IL ordinal 90 (func 0xc45a); the EV6 firmware sends it in emulation when CAN 0x30C byte 0 bits 0..1 changes |
| AVM_Option | `gear_node` | 0x07 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 7 (func 0xd007); the EV6 firmware sends it in emulation when CAN 0x477 byte 4 bits 0..3 changes |
| AVM_Btn_Show | `gear_node` | 0x0c | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 12 (func 0xd00c); the EV6 firmware sends it in emulation when CAN 0x477 byte 4 bits 4..5 changes |
| Lamp_RrTrnSigLmpLftOpnSta | `gear_node` | 0x12 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 18 (func 0xd012); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 2..3 changes |
| Lamp_RrTrnSigLmpRtOpnSta | `gear_node` | 0x13 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 19 (func 0xd013); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 4..5 changes |
| Lamp_FrTrnSigLmpLftOpnSta | `gear_node` | 0x14 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 20 (func 0xd014); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 6..7 changes |
| Lamp_FrTrnSigLmpRtOpnSta | `gear_node` | 0x15 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 21 (func 0xd015); the EV6 firmware sends it in emulation when CAN 0x416 byte 7 bits 0..1 changes |
| SVM_CaptureModeState | `gear_node` | 0x16 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 22 (func 0xd016); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 6..7 changes |
| SVM_CaptureModeViewState | `gear_node` | 0x17 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 23 (func 0xd017); the EV6 firmware sends it in emulation when CAN 0x409 byte 7 bits 0..2 changes |
| SVM_Typ | `gear_node` | 0x18 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 24 (func 0xd018); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 0..3 changes |
| SVM_Typ2 | `gear_node` | 0x19 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 25 (func 0xd019); the EV6 firmware sends it in emulation when CAN 0x409 byte 7 bits 3..6 changes |
| SVM_PhoneLimitFR_YawLft | `gear_node` | 0x26 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 38 (func 0xd026); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 0 bits 0..5 changes |
| SVM_PhoneLimitFR_YawRt | `gear_node` | 0x27 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 39 (func 0xd027); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 0 bits 6..7 changes |
| SVM_PhoneLimitFR_TiltUp | `gear_node` | 0x28 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 40 (func 0xd028); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 1 bits 4..7 changes |
| SVM_PhoneLimitFR_TiltDnCtr | `gear_node` | 0x29 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 41 (func 0xd029); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 2 bits 2..7 changes |
| SVM_PhoneLimitFR_TiltDnLft | `gear_node` | 0x2a | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 42 (func 0xd02a); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 3 bits 0..5 changes |
| SVM_PhoneLimitFR_TiltDnRt | `gear_node` | 0x2b | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 43 (func 0xd02b); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 3 bits 6..7 changes |
| SVM_PhoneLimitRR_YawLft | `gear_node` | 0x2c | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 44 (func 0xd02c); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 0 bits 0..5 changes |
| SVM_PhoneLimitRR_YawRt | `gear_node` | 0x2d | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 45 (func 0xd02d); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 0 bits 6..7 changes |
| SVM_PhoneLimitRR_TiltUp | `gear_node` | 0x2e | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 46 (func 0xd02e); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 1 bits 4..7 changes |
| SVM_PhoneLimitRR_TiltDnCtr | `gear_node` | 0x2f | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 47 (func 0xd02f); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 2 bits 2..7 changes |
| SVM_PhoneLimitRR_TiltDnLft | `gear_node` | 0x30 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 48 (func 0xd030); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 3 bits 0..5 changes |
| SVM_PhoneLimitRR_TiltDnRt | `gear_node` | 0x31 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 49 (func 0xd031); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 3 bits 6..7 changes |
| SVM_PhoneLimitLH_YawLft | `gear_node` | 0x32 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 50 (func 0xd032); the EV6 firmware sends it in emulation when CAN 0x3AC byte 0 bits 0..5 changes |
| SVM_PhoneLimitLH_YawRt | `gear_node` | 0x33 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 51 (func 0xd033); the EV6 firmware sends it in emulation when CAN 0x3AC byte 0 bits 6..7 changes |
| SVM_PhoneLimitLH_TiltUp | `gear_node` | 0x34 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 52 (func 0xd034); the EV6 firmware sends it in emulation when CAN 0x3AC byte 1 bits 4..7 changes |
| SVM_PhoneLimitLH_TiltDnCtr | `gear_node` | 0x35 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 53 (func 0xd035); the EV6 firmware sends it in emulation when CAN 0x3AC byte 2 bits 2..7 changes |
| SVM_PhoneLimitLH_TiltDnLft | `gear_node` | 0x36 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 54 (func 0xd036); the EV6 firmware sends it in emulation when CAN 0x3AC byte 3 bits 0..5 changes |
| SVM_PhoneLimitLH_TiltDnRt | `gear_node` | 0x37 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 55 (func 0xd037); the EV6 firmware sends it in emulation when CAN 0x3AC byte 3 bits 6..7 changes |
| SVM_PhoneLimitRH_YawLft | `gear_node` | 0x38 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 56 (func 0xd038); the EV6 firmware sends it in emulation when CAN 0x3AD byte 0 bits 0..5 changes |
| SVM_PhoneLimitRH_YawRt | `gear_node` | 0x39 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 57 (func 0xd039); the EV6 firmware sends it in emulation when CAN 0x3AD byte 0 bits 6..7 changes |
| SVM_PhoneLimitRH_TiltUp | `gear_node` | 0x3a | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 58 (func 0xd03a); the EV6 firmware sends it in emulation when CAN 0x3AD byte 1 bits 4..7 changes |
| SVM_PhoneLimitRH_TiltDnCtr | `gear_node` | 0x3b | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 59 (func 0xd03b); the EV6 firmware sends it in emulation when CAN 0x3AD byte 2 bits 2..7 changes |
| SVM_PhoneLimitRH_TiltDnLft | `gear_node` | 0x3c | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 60 (func 0xd03c); the EV6 firmware sends it in emulation when CAN 0x3AD byte 3 bits 0..5 changes |
| SVM_PhoneLimitRH_TiltDnRt | `gear_node` | 0x3d | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 61 (func 0xd03d); the EV6 firmware sends it in emulation when CAN 0x3AD byte 3 bits 6..7 changes |
| AVM_ZoomBtn_State | `gear_node` | 0x3e | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 62 (func 0xd03e); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 4..5 changes |
| Mirror_OSMirFldOpt | `gear_node` | 0x3f | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 63 (func 0xd03f); the EV6 firmware sends it in emulation when CAN 0x401 byte 2 bits 0..1 changes |
| SVM_FrViewBtn_Sta | `gear_node` | 0x42 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 66 (func 0xd042); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 0..2 changes |
| SVM_RrViewBtn_Sta | `gear_node` | 0x43 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 67 (func 0xd043); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 3..5 changes |
| SVM_DRVViewBtn_Sta | `gear_node` | 0x44 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 68 (func 0xd044); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 6..7 changes |
| Batt_SoCWarningAlertMsgReq | `body` | 0x13 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 19 (func 0xc413); the EV6 firmware sends it in emulation when CAN 0x418 changes |
| ICUPowerAutoCutMode | `body` | 0x15 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 21 (func 0xc415); the EV6 firmware sends it in emulation when CAN 0x418 changes |
| Batt_SoCWarningValue | `body` | 0x16 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 22 (func 0xc416); the EV6 firmware sends it in emulation when CAN 0x48F changes |
| CF_Clu_SPEED_UNIT | `body` | 0x21 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 33 (func 0xc421); the EV6 firmware sends it in emulation when CAN 0x1AB changes |
| C_RLWindowActState | `body` | 0x28 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 40 (func 0xc428); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| C_RRWindowActState | `body` | 0x29 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 41 (func 0xc429); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| C_RLWdwDetailOpenState | `body` | 0x2a | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 42 (func 0xc42a); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| C_RRWdwDetailOpenState | `body` | 0x2b | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 43 (func 0xc42b); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| Warn_SunRoofOpnSta | `body` | 0x2e | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 46 (func 0xc42e); the EV6 firmware sends it in emulation when CAN 0x422 changes |
| CF_Bms_BatEvtAlarm | `body` | 0x3d | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 61 (func 0xc43d); the EV6 firmware sends it in emulation when CAN 0x237 or 0x490 changes |
| DVRS_Prk_Crash_Prk | `body` | 0x3e | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 62 (func 0xc43e); the EV6 firmware sends it in emulation when CAN 0x3EA changes |
| DVRS_Prk_Crash_Event_Count | `body` | 0x3f | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 63 (func 0xc43f); the EV6 firmware sends it in emulation when CAN 0x3EA changes |
| DVRS_Prk_time | `body` | 0x40 | 🟡 code | stock BODY\$Bcan\$TE_RX_IL ordinal 64 (func 0xc440); the EV6 firmware sends it in emulation when CAN 0x3EA changes |
| DATC_Text_PopupReq | `climate_panel` | 0x10 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 16 (func 0xc310); the EV6 firmware sends it in emulation when CAN 0x3B2 changes |
| DATC_SmartVentDisp | `climate_panel` | 0x17 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 23 (func 0xc317); the EV6 firmware sends it in emulation when CAN 0x383 changes |
| DATC_TempDisp_Sts | `climate_panel` | 0x32 | 🟡 code | stock UNIDatcProtocol TE_RX_IL ordinal 50 (func 0xc332); the EV6 firmware sends it in emulation when CAN 0x380 changes |
| C_SunroofOpt | `seat_node` | 0x00 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 0 (func 0xd500); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_GlassPositionState | `seat_node` | 0x01 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 1 (func 0xd501); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_GlassErrorState | `seat_node` | 0x02 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 2 (func 0xd502); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_BlindPositionState | `seat_node` | 0x03 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 3 (func 0xd503); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_BlindErrorState | `seat_node` | 0x04 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 4 (func 0xd504); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_SafetyWDWOpt (seat node) | `seat_node` | 0x05 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 5 (func 0xd505); the EV6 firmware sends it in emulation when CAN 0x442 changes |
| C_RLWdwDetailOpenState (seat node) | `seat_node` | 0x0c | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 12 (func 0xd50c); the EV6 firmware sends it in emulation when CAN 0x442 or 0x464 changes |
| C_RLWindowActState (seat node) | `seat_node` | 0x0e | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 14 (func 0xd50e); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| C_RRWdwDetailOpenState (seat node) | `seat_node` | 0x0f | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 15 (func 0xd50f); the EV6 firmware sends it in emulation when CAN 0x442 or 0x464 changes |
| C_RRWindowActState (seat node) | `seat_node` | 0x11 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 17 (func 0xd511); the EV6 firmware sends it in emulation when CAN 0x464 changes |
| C_IMSOption (seat node) | `seat_node` | 0x12 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 18 (func 0xd512); the EV6 firmware sends it in emulation when CAN 0x386 changes |
| C_PTGMOpt | `seat_node` | 0x14 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 20 (func 0xd514); the EV6 firmware sends it in emulation when CAN 0x3A6 changes |
| C_PTGAntiPinchSnsr | `seat_node` | 0x15 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 21 (func 0xd515); the EV6 firmware sends it in emulation when CAN 0x3A6 changes |
| C_PTGCmdWarn | `seat_node` | 0x16 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 22 (func 0xd516); the EV6 firmware sends it in emulation when CAN 0x3A6 changes |
| C_PTGOpnClsState | `seat_node` | 0x17 | 🟡 code | stock UNIVRProtocol TE_RX_IL ordinal 23 (func 0xd517); the EV6 firmware sends it in emulation when CAN 0x3A6 changes |
| AVM_View | `gear_node` | 0x01 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 1 (func 0xd001); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| AVM_Display_Message | `gear_node` | 0x03 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 3 (func 0xd003); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| AVM_HU_RearView_Option | `gear_node` | 0x09 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 9 (func 0xd009); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| AVM_HU_FrontView_Option | `gear_node` | 0x0a | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 10 (func 0xd00a); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| AVM_Option2 | `gear_node` | 0x10 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 16 (func 0xd010); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| AVM_HU_TopView_Option | `gear_node` | 0x11 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 17 (func 0xd011); the EV6 firmware sends it in emulation when CAN 0x477 changes |
| SVM_CamAngle_FRPitch | `gear_node` | 0x1a | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 26 (func 0xd01a); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_RRPitch | `gear_node` | 0x1b | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 27 (func 0xd01b); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_LHPitch | `gear_node` | 0x1c | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 28 (func 0xd01c); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_LHYaw | `gear_node` | 0x1d | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 29 (func 0xd01d); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_LHRoll | `gear_node` | 0x1e | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 30 (func 0xd01e); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_RHPitch | `gear_node` | 0x1f | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 31 (func 0xd01f); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_RHYaw | `gear_node` | 0x20 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 32 (func 0xd020); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_CamAngle_RHRoll | `gear_node` | 0x21 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 33 (func 0xd021); the EV6 firmware sends it in emulation when CAN 0x409 changes |
| SVM_TopViewInfoA | `gear_node` | 0x22 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 34 (func 0xd022); the EV6 firmware sends it in emulation when CAN 0x476 changes |
| SVM_TopViewInfoB | `gear_node` | 0x23 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 35 (func 0xd023); the EV6 firmware sends it in emulation when CAN 0x476 changes |
| SVM_TopViewInfoC | `gear_node` | 0x24 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 36 (func 0xd024); the EV6 firmware sends it in emulation when CAN 0x476 changes |
| SVM_TopViewInfoD | `gear_node` | 0x25 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 37 (func 0xd025); the EV6 firmware sends it in emulation when CAN 0x476 changes |
| SVM_Typ3 | `gear_node` | 0x41 | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 65 (func 0xd041); the EV6 firmware sends it in emulation when CAN 0x476 changes |
| AVM_Version | `gear_node` | 0x0b | 🟡 code | stock UNICameraProtocol TE_RX_IL ordinal 11 (func 0xd00b); the EV6 firmware sends it in emulation when CAN 0x477 changes, each byte from its own CAN byte |
| CF_CLU_WelcomeStartReq | `status_rx` | 0x01 | 🟡 code | stock UNIClusterProtocol TE_RX_IL ordinal 1 (func 0xcd01); the EV6 firmware sends it in emulation when CAN 0x478 changes |
| TMU_eCall | `tmu_rx` | 0x00 | 🟡 code | stock TMUService TMU\$TMUcan RES_ECALL_STATE (func 0xcb00) -> mECallRequest; the EV6 firmware sends it in emulation when CAN 0x3E7 changes |
| TMU_eCall_Fail | `tmu_rx` | 0x02 | 🟡 code | stock TMUService TMU\$TMUcan RES_ECALL_FAIL (func 0xcb02) -> mECallFailState; the EV6 firmware sends it in emulation when CAN 0x3E8 changes |
| ADP_MAKER_ID | `active_sound` | 0x01 | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 1; the EV6 firmware sends it in emulation when CAN 0x61D changes |
| ADP_SUPPORT_ACTIVE_SOUND | `active_sound` | 0x02 | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 2; the EV6 firmware sends it in emulation when CAN 0x61D changes |
| ADP_ASD_MASTER_VOLUME_STATE | `active_sound` | 0x03 | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 3; the EV6 firmware sends it in emulation when CAN 0x61A changes |
| ADP_EV_ASD_MODE_STATE | `active_sound` | 0x0b | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 11; the EV6 firmware sends it in emulation when CAN 0x61A changes |
| ADP_EV_ASD_CUSTOM_MODE_STATE | `active_sound` | 0x0c | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 12; the EV6 firmware sends it in emulation when CAN 0x61A changes |
| ADP_EV_ASD_CUSTOM_VOLUME_STATE | `active_sound` | 0x0d | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 13; the EV6 firmware sends it in emulation when CAN 0x61A changes |
| ADP_EV_ASD_APS_STATE | `active_sound` | 0x0e | 🟡 code | HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 14; the EV6 firmware sends it in emulation when CAN 0x61A changes |
| Smart IMS data | `system_rx` | 0x4b | 🟡 code | stock SystemService SYS_IMS_DATA_M_RESP 0x814b -> ISmartIMSListener.onIMSDataReceived; layout of HKMC_VehicleSetting SmartIMSService.r() for CAN DB generation > 0 (another layout for 0); bytes 7, 8 and 10 unnamed; the relax warnings 1-5 pick a popup. In emulation CAN 0x386 bits 8..9 drive SmartIMSOption, 0x2A6 bits 0..2 the passenger relax warning |
| Seat positioning | `system_rx` | 0x4f | 🟡 code | stock SystemService SYS_SEAT_POSITIONING_M_RESP 0x814f -> onSeatPositioningDataReceived; layout of HKMC_VehicleSetting SmartIMSService for record type 0 and CAN DB generation > 0, names from its log strings; bytes 9 and 10 unread. In emulation CAN 0x387 bit 0 sets Driver slide forward, 0x386 bits 43..46 the byte 11 fields |
| Mood lamp status | `system_rx` | 0x5d | 🟡 code | stock SystemService SYS_SML_STATUS_M_RESP 0x815d -> broadcast com.mobis.intent.action.SML_STATUS_CHANGED; layout of HKMC_VehicleSetting LightService for CAN DB generation > 0. In emulation from CAN 0x455: 10-bit colours, 5-bit brightness |
| RVM and AVM support | `camera` | 0x52 | 🟡 code | stock PgsService SYS_RVM_AVM_SUPPORT_M 0x8152: RVM support 1 = supported; RVM type flags 1 dynamic guideline, 2 driving rear view, 4 trailer view, 8 camera screen change; RVM type 2 1 DRVM soft key, 4 children school vehicle; Button state 1 off, 2 on; Rear view button state 1 rear top view, 2 rear view; the AVM/LVS path reads only AVM type (the SVM type). In emulation CAN 0x409 bits 0..3 drive AVM type, 0x415 the rest |
| ADAS parking option info | `camera` | 0x7c | 🟡 code | stock PgsService SYS_ADAS_PRK_OPT_INFO_M 0x817c -> mIsADASPrkOptionInfo, 4 flags; 0x2 is PCA new spec (isSupportPcaNewSpec). In emulation from CAN 0x167 bits 48..51 |
| RSPA info | `rspa_rx` | 0x02 | 🟡 code | stock PgsService RSPA_INFO_M_RESP 0x9302 -> onRspaInfoChanged(info, value); value codes per item in com.hkmc.pgs.RspaConstants. The answer to rspa-info-request. In emulation from CAN 0x16B |
| DVRS status | `dvrs_rx` | 0x03 | 🟡 code | stock DVRSService DVRS_STATUS_M_RESP 0x9203, the CAN DB generation 2 layout (generation 0 mirrors the bits); display request 5 starts a DVRS update, 8 a special mode. In emulation CAN 0x3EA byte for byte |
| User profile phone number | `usm_rx` | 0x19 | 🟡 code | stock USMService USM_UserProfile_Rx_NFC_1_Long_M 0x9119 -> strUserProfile_PhoneNumberOnWPC, the 48-bit little-endian number in hex. In emulation from CAN 0x430 |
| tele-communication-start | `tele_tx` | 0xc0 | 🟡 code | stock TM_HSCANPacketRunner.sendCommunicationStartFrame (com.infobank, TAppService): [c0] every 500 ms until an answer with cmd 0xc0 comes back on the hscan_mux socket, which hscand fills from SPI, not from this link |
| bcan-validity-request | `tele_tx` | 0xc7 | 🟡 code | stock BCMService.isBcanValid: sendPacket(0x8e, 0x0b, 1, 0x0b, 0xc7, [c7]) at micom ready, then every 1 s until B-CAN validity reports byte 1 = 1 (as send: bcan-valid-request) |
| datc-clock | `clock_tx` | 0x33 | 🟡 code | stock DATCService.sendTimer: HU_DATC_CLOCK_C_REQ (TE_TX_IL ordinal 51), every 1 s from micom ready; getClockCanData fills the calendar only once real time is set, else 0 or the source, 3, ff ff ff 0f 3 ff ff 3 and the source again (seen in emulation as 00 03 ff ff ff 0f 03 ff ff 03 00) |
| rspa-info-request | `rspa_tx` | 0x02 | 🟡 code | stock PgsService.requestRspaInfo: RSPA_INFO_C_REQ sendPacket(0x94, 0x1302, [info]), a binder call from HKMC_RearCamera; answered by RSPA info |
| rspa-control | `rspa_tx` | 0x01 | 🟡 code | stock PgsService.requestRspaControl: RSPA_CTRL_C_REQ sendPacket(0x94, 0x1301, [control, value]); cameraHandover, requestHandover and the remote engine status send disp_rdy 1 (display possible); disp_rdy values 0 impossible, 1 possible, 3 invalid |

## Match

| Key | Value |
| --- | --- |
| vehicle_info | [204] |
| status | 🟢 captured |
| ref | stock /proc/cmdline, 2026-11-07 (ro.product.device=wp_daudioplus_cvev_us) |

## Headers

| Name | Header | Direction | Status | Ref |
| --- | --- | --- | --- | --- |
| active_sound | `57 cc 00 d7` | from_micom | 🟡 code | HKMC_VehicleSetting ActiveSoundService |
| audio_tx | `85 02 01 02` | to_micom | 🟢 captured | stock micomd strace, source switch |
| body | `44 c1 00 c4` | from_micom | 🟢 captured | doors; repeats seat heat and windows |
| body_tx | `c1 44 00 44` | to_micom | 🟡 code | stock BCMService sendPacket(0xc1, 0x44, 0, 0x44, ordinal) |
| camera | `01 c4 01 81` | from_micom | 🟢 captured |  |
| camera_node_tx | `c4 50 00 50` | to_micom | 🟢 captured | micom-tap strace on an EV6, 2026-12-08: the camera menu's Rear View Parking Guide Lines; camera_node's (gear_node's) reverse |
| camera_tx | `c4 01 01 01` | to_micom | 🟢 captured | micom-tap strace on an EV6, 2026-12-08: the camera menu's Extended Rear View Monitor |
| climate_panel | `43 c2 00 c3` | from_micom | 🟢 captured |  |
| clock_tx | `c2 43 00 43` | to_micom | 🟢 captured |  |
| cluster_rx | `0d 8f 01 8d` | from_micom | 🟢 captured | battery and cruise; cluster_tx's reverse |
| cluster_tx | `8f 0d 01 0d` | to_micom | 🟢 captured | the ack profile frame; stock ClusterService |
| diag_relay | `40 c7 80 c0` | from_micom | 🟢 captured | stock HscanMicomService (rcvId 0xc7); seen only in logs taken while Car Scanner polled over OBD. Its requests (c7 40 80 40 cmd 0xad, UDS 22 01 02-05 and 0a-0c) also go out every 5 minutes from the SoC with no tester attached (EV6 logs 2026-12-08, 22:28-00:15), most likely from the stock hscand, which HscanMicomService starts and which sends through HscanMicomService.sendPacket; not confirmed which process |
| display_rx | `08 8c 01 88` | from_micom | 🟡 code | EV6 micom firmware V002.208, firmware emulation |
| display_tx | `8c 08 01 08` | to_micom | 🟡 code | EV6 micom firmware V002.208, firmware emulation |
| dvrs_rx | `12 93 01 92` | from_micom | 🟡 code | stock DVRSService (rcvId 0x93) |
| gear_node | `50 c4 00 d0` | from_micom | 🟢 captured | micomd capture, 2026-11-10, P/D/N/R shifts |
| hev | `0c 88 01 8c` | from_micom | 🟢 captured | logcat MicomD 2026-10-16 |
| hev_tx | `88 0c 01 0c` | to_micom | 🟢 captured | the poll frame's; HEVService sendPacket(0x88, 0x0c, func) |
| keys | `07 84 01 87` | from_micom | 🟢 captured |  |
| monitor_tx | `8c 08 01 08` | to_micom | 🟡 code | stock lights.tcc803x.so set_backlight_state; MicomHeader\$DeviceId MID_MONITOR = 8 |
| poll_tx | `88 0c 01 0c` | to_micom | 🟢 captured |  |
| rspa_rx | `13 94 01 93` | from_micom | 🟡 code | stock PgsService RSPA_INFO_M_RESP |
| rspa_tx | `94 13 01 13` | to_micom | 🟡 code | stock PgsService.requestRspaInfo / requestRspaControl |
| seat_node | `55 ca 00 d5` | from_micom | 🟢 captured | seat heat; the driver's door switches |
| status_rx | `4d c3 00 cd` | from_micom | 🟢 captured | micom-tap strace on an EV6, 2026-12-08: the brightness button |
| status_tx | `c3 4d 00 4d` | to_micom | 🟢 captured |  |
| system_rx | `01 8a 01 81` | from_micom | 🟢 captured | the CPU-alive request |
| system_tx | `8a 01 01 01` | to_micom | 🟢 captured | the CPU-alive reply |
| tele_rx | `0b 8e 01 8b` | from_micom | 🟢 captured | stock BCMService 0x8bc3/0x8bc7; 0x8bc3 seen unasked |
| tele_tx | `8e 0b 01 0b` | to_micom | 🟡 code | stock BCMService CAN validity requests (sendPacket(0x8e, 0x0b, func 0x0bxx)) |
| tmu_rx | `4b c5 00 cb` | from_micom | 🟡 code | stock TMUService (rcvId 0xc5) |
| tmu_tx | `c7 40 00 40` | to_micom | 🟡 code | stock TM_HSCANPacketRunner.sendPacket (fncode TMU1 0x40: cmd = TMU1_CF_TMU_* index, payload = the rest) |
| tuner_rx | `03 87 01 83` | from_micom | 🟢 captured | micom-tap strace on an EV6, 2026-12-08: the echo of every tuner_tx frame |
| tuner_tx | `87 03 01 03` | to_micom | 🟢 captured | micom-tap strace on an EV6, 2026-12-08, 224 frames; stock RadioService.sendSetSubFrequencyCommand (func 0x0304) |
| usm_rx | `11 92 01 91` | from_micom | 🟢 captured | stock USMService; deltas seen at IGN on |
| usm_tx | `92 11 01 11` | to_micom | 🟡 code | stock USMService sendPacket(0x92, 0x11, func 0x11xx) |
| vr_tx | `ca 55 00 55` | to_micom | 🟡 code | stock VRService.sendCommand: sendPacket(0xca, 0x55, 0, 0x55, TE_TX_IL ordinal, [value]) |

## Enums

| Enum | Values | Used by |
| --- | --- | --- |
| ac_current | **0** default<br>**1** maximum<br>**2** reduced<br>**3** minimum | AC charging current: AC charging current; ev-charging-current: current; ev-charging-current-ready: current |
| acc_edge | **1** off<br>**2** on | ACC edge: ACC |
| adm | **0** off<br>**1** on | Variant code: ADM |
| amp_maker | **0** initial<br>**1** mobis<br>**2** beats_by_dre<br>**3** harman_becker<br>**4** bose<br>**5** bang_olufsen<br>**6** meridian | Module versions: Amp maker |
| audio_can_error | **0** none<br>**1** bus_off<br>**2** ccl_fatal<br>**3** overrun<br>**4** full_can<br>**5** single_line<br>**6** single_limp_home | Audio error log, CAN: Error |
| audio_dsp_error | **0** none<br>**1** dirana_watchdog<br>**2** i2c_pend<br>**3** i2c_reset | Audio error log, DSP: Error |
| audio_external_amp_error | **0** none<br>**1** mute<br>**2** delay<br>**3** spdif<br>**4** reset_init<br>**5** not_connected<br>**6** no_maker_id<br>**7** hu_delay | Audio error log, external amp: Error |
| audio_fram_error | 9 values, below | Audio error log, FRAM: Error |
| audio_internal_amp_error | **0** none<br>**1** open<br>**2** initialization<br>**3** mute<br>**4** only_init<br>**5** enable<br>**6** dc_offset | Audio error log, internal amp: Error |
| audio_voice_dsp_error | **0** none<br>**1** error<br>**2** undefined | Audio error log, voice DSP: Error |
| auto_adjust | **1** auto<br>**2** manual | backlight-auto-adjust: mode |
| auto_lock_mode | **2** enable_on_speed<br>**3** enable_on_shift | USM_DrTk_SET_M_RESP: AUTOLOCKIBU |
| auto_unlock_mode | **1** off<br>**2** enable_at_vehicle_off<br>**3** enable_on_shift_to_p | USM_DrTk_SET_M_RESP: AUTOUNLOCKIBU |
| batt_cond_failure | **1** range<br>**2** temperature_optimal<br>**3** heat_management | Battery conditioning failure: Battery conditioning failure; HEV status (full): Battery conditioning failure |
| batt_cond_mode | **0** default<br>**1** off<br>**2** on | Battery conditioning mode: Battery conditioning mode; HEV status (full): Battery conditioning mode; batt-cond-mode: mode |
| boot_mode | 19 values, below | Boot record (full): Boot mode; Boot record: Boot mode |
| brightness_button | **0** released<br>**1** up<br>**2** down | Brightness button: Button |
| camera | **0** r_cam<br>**1** r_cam_old<br>**2** lvs<br>**3** avm | Variant code: Camera |
| camera_mode | **0** analog<br>**1** digital | Variant code: Camera mode |
| camera_status | **0** cameraoff<br>**1** front_camera_on<br>**2** rear_camera_on | Front/rear camera status: Camera |
| charge_door | **1** open<br>**2** close | charge-door: action |
| climate_airflow_set | **1** face<br>**2** face_and_feet<br>**3** feet<br>**4** feet_and_defrost | climate-airflow-set: mode |
| climate_screen | **0** closed<br>**1** open | climate-screen: state |
| climate_step | **1** up<br>**2** down | climate-driver-temp-step: step; climate-passenger-temp-step: step; climate-fan-step: step |
| climate_zones_set | **1** independent<br>**2** synced | climate-zones-set: zones |
| cluster_theme | **1** theme_a<br>**2** theme_b<br>**3** theme_c | USM_CLU_SET_ETC_M_RESP: THEMESTATUSNEW |
| country | 23 values, below | Variant code: Country; Version info: Micom region |
| cruise | **0** inactive<br>**2** active | Cruise control: Cruise control |
| datc_am_pm | **0** none<br>**1** am<br>**2** pm<br>**3** not_set | datc-clock: am_pm |
| datc_century | **0** other<br>**1** c20<br>**2** c21<br>**3** not_set | datc-clock: century |
| datc_time_format | **0** other<br>**1** h12<br>**2** h24<br>**3** not_set | datc-clock: time_format |
| datc_time_source | **0** not_set<br>**1** manual<br>**2** gps_auto | datc-clock: time_source; datc-clock: time_source_repeat |
| day_night | **0** day<br>**1** night | cluster-day-night: mode |
| dct_warning | **0** normal_display<br>**1** clutch_off<br>**2** none_eol<br>**3** start_hold<br>**255** none | DCT warning: Warning |
| dim_mode | **0** auto<br>**1** day<br>**2** night<br>**3** manual | Boot record (full): Dim mode; Boot record: Dim mode; backlight-dim-mode: mode |
| distance_unit | **0** m<br>**1** km<br>**2** mi<br>**3** ft<br>**4** yd | tbt-turn: unit; tbt-points: p1_unit; tbt-points: p2_unit; tbt-points: p3_unit; cluster-sub-info: remaining_unit |
| distance_unit_code | **1** miles<br>**2** km | Units (USM): Distance unit code; Units (USM) distance delta: Distance unit code |
| dvd_region | **0** worldwide<br>**1** us<br>**2** eur<br>**3** kor<br>**4** c_s_america<br>**5** rus<br>**6** chn | Variant code: DVD region |
| external_amp | **0** actune<br>**1** lexicon | Variant code: External amp |
| fuel_type | **0** none<br>**1** gas<br>**2** lpg<br>**3** diesel<br>**4** ffv | Fuel type: Type |
| gui_theme | **0** default<br>**1** hyundai<br>**2** kia<br>**3** white<br>**4** black<br>**5** genesis | hu-theme: theme |
| heater_cmd | **0** off<br>**1** on | vr-wheel-heat: value |
| hu_type | **0** daudio<br>**1** daudio_plus | Variant code: HU type |
| hvac_type | **0** mtc<br>**1** fatc<br>**255** none | HVAC type: Type |
| illumination | **0** night<br>**1** day | Illumination: Illumination; Boot record (full): Illumination; Boot record: Illumination |
| main_volume | 46 values, below | main-volume: level |
| maneuver | 42 values, below | tbt-turn: maneuver |
| off_on_bit | **0** off<br>**1** on | USM_Seat_ETC_M_RESP: CLIMATE_CONTROL_ECO_MODE; climate-auto-defog: state; climate-smart-ventilation: state; climate-ac-set: state; climate-driver-only-set: state; climate-heat-set: state; extended-rear-view-monitor: state; Smart ventilation: State |
| off_on_bit_inverted | **0** on<br>**1** off | Auto defog: State |
| one_touch_turn_signal | **1** off<br>**2** flashes_3<br>**3** flashes_5<br>**4** flashes_7 | USM_Light_SET_Lamp_M_RESP: ONETOUCHTURNSIGNAL |
| operation | **0** released<br>**1** operating | nav-operation: status |
| period | **1** day<br>**2** night | backlight-period-level: period |
| power_state | **0** rail_off<br>**1** power_off_request<br>**3** bus_sleep<br>**4** acc_off_hold<br>**5** acc_on<br>**6** stop<br>**7** standby | Power state: Power state; Power state (ACC on): Power state |
| press | **1** press | climate-auto-press: press |
| radio_region | **0** khz_9_100<br>**1** khz_10_200<br>**2** khz_9_50<br>**3** khz_10_100<br>**4** khz_9_200<br>**5** khz_9_100_am_522<br>**6** khz_10_100_fm_76 | Variant code: Radio region |
| reset_reason | 20 values, below | Boot record (full): Reset reason; Boot record: Reset reason |
| rspa_control | **0** cancel_input<br>**1** mode_set_stat<br>**2** disp_rdy<br>**3** mode_select | rspa-control: control |
| rspa_info | 19 values, below | RSPA info: Info; rspa-info-request: info |
| sched_charge_mode | **0** off<br>**2** prioritize_off_peak<br>**3** off_peak_only | Schedule settings: Scheduled charging mode; ev-off-peak: mode |
| seat_easy_access | **1** off<br>**2** normal<br>**3** extended | USM_Convenience_SET_ETC_M_RESP: SEATEASYACCESS |
| seat_step | **2** off<br>**3** vent_1<br>**4** vent_2<br>**5** vent_3<br>**6** heat_1<br>**7** heat_2<br>**8** heat_3 | usm-rearseat-h: value; usm-front-seat-heat-set: value |
| setting_off_on | **1** off<br>**2** on | USM_DrTk_SET_M_RESP: TWOPRESSUNLOCKIBU; USM_Cluster_SET_Service_M_RESP: ENABLESERVICEINTERNAL; USM_Cluster_SET_Content_Vol_M_RESP: ICYROADWARNING; USM_Cluster_SET_Content_Vol_M_RESP: WELCOMESOUND; USM_Cluster_SET_Content_Vol_M_RESP: THEMEAUTOSETSTATUS; USM_Light_SET_Lamp_M_RESP: HEADLIGHTDELAY; USM_Light_SET_Lamp_M_RESP: HIGHBEAMASSIST; USM_Convenience_SET_ETC_M_RESP: ENABLEONDOORUNLOCK; USM_Convenience_SET_ETC_M_RESP: WIRELESSCHARGINGSYSTEMFRONT; USM_DrTk_SET_ETC_M_RESP: REMOTEWINDOW; USM_Convenience_SET_ETC_ADD_M_RESP: REAROCCUPANTALERTNEW; CF_Datc_DefLogic_USM_State: CF_Datc_DefLogic_USM_State; Rear view guide lines: State; vehicle-interface-on: enable; cluster-blue-light-filter: state; climate-ac-auto-dry: state; climate-defog-defrost: state; climate-auto-dehumidify: state; climate-recirculate-on-washer: state; rear-view-guide-lines: state; Automatic dehumidify: State; DATC_WshFldUSMSta: DATC_WshFldUSMSta; DATC_AfterBlowUSMSta: DATC_AfterBlowUSMSta |
| setting_off_on_unavailable | **1** off<br>**2** on<br>**3** unavailable | USM_Convenience_SET_ETC_M_RESP: ENABLEONDRIVERAPPROACH |
| shutdown_ack | **1** power_off_request<br>**2** rail_off | shutdown-ack: stage |
| smk_engine | **1** running | C_SMKTeleEngineRunning: C_SMKTeleEngineRunning |
| sub_tuner | **1** sub | radio-sub-tune: tuner |
| svm_mode | **1** mhz_111_8<br>**2** mhz_97_5 | svm-mode: mode; SVM mode: Mode |
| temperature_unit_code | **0** celsius<br>**1** fahrenheit | Units (USM): Temperature unit code; Units (USM) temperature delta: Temperature unit code |
| trip_unit | **1** km<br>**2** mile | Distance to empty: Unit |
| usm_all_seat_moving_set_item | 15 values, below | usm-all-seat-moving-set: item |
| usm_clu_right_gauge_item | 13 values, below | usm-clu-right-gauge: item |
| usm_clu_set_etc_item | **0** cluster_3_d_status<br>**1** cluster_theme_status_new | usm-clu-set-etc: item |
| usm_cluster_set_content_vol_item | 10 values, below | usm-cluster-set-content-vol: item |
| usm_cluster_set_service_item | **2** enable_service_interval<br>**3** service_distance<br>**4** service_duration<br>**5** reset_service_interval | usm-cluster-set-service: item |
| usm_cms_set_item | **0** camera_monitor_system_auto_reverse<br>**1** camera_monitor_system_vision_mirror_lane_change_assistant<br>**2** camera_monitor_system_use_rheostat_level<br>**3** camera_monitor_system_day_bright_level_lh_status<br>**4** camera_monitor_system_night_bright_level_lh_status<br>**5** camera_monitor_system_day_bright_level_rh_status<br>**6** camera_monitor_system_night_bright_level_rh_status<br>**7** camera_monitor_system_brightness_reset | usm-cms-set: item |
| usm_convenience_set_etc_add_item | **0** convenience_rear_occupant_alert_new<br>**1** convenience_rear_occupant_alert_new_sensor<br>**2** convenience_cabin_ventilation_alert<br>**3** convenience_passenger_air_bag | usm-convenience-set-etc-add: item |
| usm_convenience_set_etc_item | 14 values, below | usm-convenience-set-etc: item |
| usm_convenience_set_ventilated_item | **2** convenience_seat_warmer<br>**3** convenience_driversteeringwheel | usm-convenience-set-ventilated: item |
| usm_digitalkey_2nd_item | **0** digital_key2_card_key_enable<br>**1** digital_key2_owner_phone<br>**2** digital_key2_digital_key_profile<br>**3** digital_key2_valet_digital_key_reset | usm-digitalkey-2nd: item |
| usm_driver_assi_set_drassi_item | 13 values, below | usm-driver-assi-set-drassi: item |
| usm_driver_assi_set_etc_item | 13 values, below | usm-driver-assi-set-etc: item |
| usm_driver_assi_set_safety_item | 26 values, below | usm-driver-assi-set-safety: item |
| usm_driver_assi_set_warn_item | **1** assistance_driver_attention_warning<br>**2** assistance_warning_timing<br>**3** assistance_warning_volume<br>**4** assistance_haptic_warning<br>**32** assistance_forward_attention_warn<br>**35** assistance_lka_warning_off<br>**38** assistance_lka_warning_beep | usm-driver-assi-set-warn: item |
| usm_drtk_set_etc_item | **0** door_all_power_door_open<br>**1** door_remote_window | usm-drtk-set-etc: item |
| usm_drtk_set_item | 14 values, below | usm-drtk-set: item |
| usm_eco_vehicle_etc_item | **0** deceleration<br>**1** linkto_navigation_route | usm-eco-vehicle-etc: item |
| usm_eco_vehicle_item | 12 values, below | usm-eco-vehicle: item |
| usm_ergo_item | **0** ergo_comfortable_stretch<br>**1** ergo_comfortable_stretch_time<br>**2** ergo_alertness_assist<br>**3** ergo_alertness_assist_time<br>**4** ergo_posture_assist<br>**5** ergo_smart_support<br>**6** ergo_active_dis | usm-ergo: item |
| usm_front_seat_heat_set_item | **0** front_seat_heat_drv_step<br>**1** front_seat_heat_ast_step | usm-front-seat-heat-set: item |
| usm_healthcare_item | **0** health_care_set_state<br>**1** health_care_sos_state<br>**2** health_care_sos_request | usm-healthcare: item |
| usm_hud_set_content_selection_item | **1** hud_turnby_turn<br>**2** hud_traffic_info<br>**3** hud_driving_assist_info<br>**4** hud_lane_safety_info<br>**6** hud_blind_spot_safety_info<br>**7** hud_av_info | usm-hud-set-content-selection: item |
| usm_hud_set_disp_ctrl_item | **1** hud_control_state<br>**2** hud_height<br>**5** hud_rotation<br>**8** hud_brightness | usm-hud-set-disp-ctrl: item |
| usm_hud_set_etc_item | **1** hud_in_sport_mode<br>**2** hud_speed<br>**3** hud_ar_left_right<br>**4** hud_ar_view<br>**5** hud_in_sport_mode2<br>**6** hud_ims_auto_save_status | usm-hud-set-etc: item |
| usm_hud_set_speed_odometer_item | **1** hud_speed_number_size<br>**2** hud_speed_color | usm-hud-set-speed-odometer: item |
| usm_light_set_lamp_item | 11 values, below | usm-light-set-lamp: item |
| usm_pwr_folding_item | **1** lh_folding_sw<br>**2** lh_un_folding_sw<br>**3** rh_folding_sw<br>**4** rh_un_folding_sw<br>**9** rl_forward_sw<br>**10** rr_forward_sw<br>**11** rl_backward_sw<br>**12** rr_backward_sw | usm-pwr-folding: item |
| usm_rearseat_h_item | **1** rear_seat_heat_left_step<br>**2** rear_seat_heat_right_step | usm-rearseat-h: item |
| usm_seat_2nd_reg_l_item | 15 values, below | usm-seat-2nd-reg-l: item |
| usm_seat_2nd_reg_r_item | 15 values, below | usm-seat-2nd-reg-r: item |
| usm_seat_etc_item | **0** lateral_seat_support<br>**1** climate_control_eco_mode | usm-seat-etc: item |
| usm_smartims20_item | **0** smart_ims_on_off<br>**1** lumbar_stabilization_system | usm-smartims20: item |
| usm_swrc_set_item | **0** swrc_steeringwheel_warmer_set | usm-swrc-set: item |
| usm_towmode_item | **0** drive_mode_tow_weight | usm-towmode: item |
| usm_unit_set_item | **1** distance_speed_unit<br>**2** temperature_unit<br>**3** fuel_efficiency_unit_km<br>**4** fuel_efficiency_unit_mile<br>**5** tire_air_pressure<br>**6** torque_unit<br>**7** turbo_unit<br>**250** on_micom_ready | usm-unit-set: item |
| usm_userprofile_setting_item | 10 values, below | usm-userprofile-setting: item |
| utility_mode | **0** none<br>**1** off<br>**2** on | VCU_UTILMODUSMSTA: VCU_UTILMODUSMSTA; ev-utility-mode: mode |
| vehicle | 128 values, below | Variant code: Vehicle; Version info: Micom vehicle |
| volume_store | **0** kept<br>**1** not_kept | main-volume: store |
| warning_flag | **1** warning | C_FOBBatteryStatusInfo: C_FOBBatteryStatusInfo; C_BrakeFluidSw: C_BrakeFluidSw |
| window_cmd | **1** step_down<br>**2** step_up<br>**5** auto_down<br>**6** auto_up | window-driver: action; window-passenger: action |

### audio_fram_error

| Value | Name |
| --- | --- |
| 0 | none |
| 1 | open |
| 2 | write |
| 3 | read |
| 4 | initialization |
| 5 | write_variant |
| 6 | read_variant |
| 7 | write_dimm_pram |
| 8 | read_dimm_pram |

### boot_mode

| Value | Name |
| --- | --- |
| 1 | boot_normal |
| 2 | door_unlock |
| 3 | balarm_status |
| 4 | panic |
| 5 | sms_message |
| 6 | cd_eject |
| 7 | door_open |
| 8 | charging |
| 9 | update_reservation |
| 10 | rrseatremand_alarm |
| 11 | wlight_on |
| 12 | bat_soc_alert |
| 13 | trunk_open |
| 14 | rmt_eng_run |
| 15 | batt_status_alarm |
| 16 | dvrs_rec_crash_prk_alarm |
| 17 | modem_96_168_end |
| 18 | reservation_download |
| 255 | rtc_wakeup |

### country

| Value | Name |
| --- | --- |
| 0 | korea |
| 1 | us |
| 2 | china |
| 3 | general |
| 4 | middleeast |
| 5 | europe |
| 6 | canada |
| 7 | russia |
| 8 | turkey |
| 9 | australia |
| 10 | guam |
| 11 | india |
| 12 | mexico |
| 13 | brazil |
| 14 | iran |
| 15 | ge |
| 16 | japan |
| 17 | indonesia |
| 18 | singapore |
| 19 | thailand |
| 20 | vietnam |
| 21 | philippines |
| 22 | malaysia |

### main_volume

| Value | Name |
| --- | --- |
| 0 | level_0 |
| 5 | level_1 |
| 12 | level_2 |
| 18 | level_3 |
| 22 | level_4 |
| 25 | level_5 |
| 28 | level_6 |
| 31 | level_7 |
| 33 | level_8 |
| 35 | level_9 |
| 37 | level_10 |
| 39 | level_11 |
| 40 | level_12 |
| 41 | level_13 |
| 42 | level_14 |
| 43 | level_15 |
| 44 | level_16 |
| 45 | level_17 |
| 46 | level_18 |
| 47 | level_19 |
| 48 | level_20 |
| 49 | level_21 |
| 50 | level_22 |
| 51 | level_23 |
| 52 | level_24 |
| 53 | level_25 |
| 54 | level_26 |
| 55 | level_27 |
| 56 | level_28 |
| 57 | level_29 |
| 58 | level_30 |
| 59 | level_31 |
| 60 | level_32 |
| 61 | level_33 |
| 62 | level_34 |
| 63 | level_35 |
| 64 | level_36 |
| 65 | level_37 |
| 66 | level_38 |
| 67 | level_39 |
| 69 | level_40 |
| 71 | level_41 |
| 72 | level_42 |
| 73 | level_43 |
| 74 | level_44 |
| 75 | level_45 |

### maneuver

| Value | Name |
| --- | --- |
| 0 | none |
| 1 | no_info |
| 2 | depart |
| 3 | dest_reached |
| 4 | near_dest |
| 5 | arrived_off_map |
| 6 | off_road |
| 7 | off_map |
| 8 | no_route_guide |
| 9 | calc_route |
| 10 | recalc_route |
| 32 | roundabout_exit_right |
| 33 | roundabout_exit_left |
| 64 | unknown |
| 65 | straight |
| 66 | slight_right |
| 67 | turn_right |
| 68 | sharp_right |
| 69 | sharp_left |
| 70 | turn_left |
| 71 | slight_left |
| 72 | uturn_left |
| 73 | uturn_right |
| 81 | off_ramp_right |
| 82 | off_ramp_left |
| 86 | off_ramp |
| 96 | roundabout_96 |
| 97 | roundabout_97 |
| 99 | roundabout_99 |
| 100 | roundabout_100 |
| 102 | roundabout_102 |
| 103 | roundabout_103 |
| 104 | roundabout_104 |
| 105 | roundabout_105 |
| 106 | roundabout_106 |
| 107 | roundabout_107 |
| 112 | destination |
| 115 | arrived |
| 172 | on_ramp |
| 173 | on_ramp_right |
| 174 | on_ramp_left |
| 176 | ferry |

### reset_reason

| Value | Name |
| --- | --- |
| 0 | normal |
| 1 | micom_watch_dog |
| 2 | reset_request_pin |
| 3 | reset_protocol |
| 4 | manual_reset |
| 5 | cpu_alive_not_recv |
| 6 | fram_init |
| 7 | self_diag |
| 8 | variant_save |
| 9 | reset_packet_log_dump |
| 10 | ket_reset |
| 11 | factory_reset |
| 12 | uart_dma_deactive |
| 13 | batt_4_5_off |
| 14 | micom_internal |
| 15 | cpu_only_reset |
| 16 | shutdown_reserve_update |
| 17 | dsp_init_error |
| 18 | stuck_cpu_boot_pin |
| 19 | stuck_cpu_boot_msg |

### rspa_info

| Value | Name |
| --- | --- |
| 1 | avn_dis |
| 2 | avnmod_dis |
| 3 | avnmod_num_dis |
| 4 | avnsub_view_dis |
| 5 | avnhmi_dis |
| 6 | avnmod_pl_dis |
| 7 | avnmod_pr_dis |
| 8 | avnmod_pdfl_dis |
| 9 | avnmod_pdfr_dis |
| 10 | avnmod_pdrl_dis |
| 11 | avnmod_pdrr_dis |
| 12 | avnmod_adl_dis |
| 13 | avnmod_adr_dis |
| 14 | pdw_swind_on_req |
| 15 | rspa_var |
| 16 | upper_left_type_dis |
| 17 | lower_left_type_dis |
| 18 | upper_right_type_dis |
| 19 | lower_right_type_dis |

### usm_all_seat_moving_set_item

| Value | Name |
| --- | --- |
| 0 | all_seat_moving_drv_slide_fwd_sw |
| 1 | all_seat_moving_drv_slide_bwd_sw |
| 2 | all_seat_moving_drv_rcl_fwd_sw |
| 3 | all_seat_moving_drv_rcl_bwd_sw |
| 4 | all_seat_moving_ast_slide_fwd_sw |
| 5 | all_seat_moving_ast_slide_bwd_sw |
| 6 | all_seat_moving_ast_rcl_fwd_sw |
| 7 | all_seat_moving_ast_rcl_bwd_sw |
| 8 | all_seat_moving_rl_slide_fwd_sw |
| 9 | all_seat_moving_rl_slide_bwd_sw |
| 10 | all_seat_moving_rr_slide_fwd_sw |
| 11 | all_seat_moving_rr_slide_bwd_sw |
| 12 | all_seat_moving_seat_position_memory |
| 13 | all_seat_moving_psm_seat_position |
| 250 | all_seat_moving_request_current_status |

### usm_clu_right_gauge_item

| Value | Name |
| --- | --- |
| 0 | cluster_rpm_comfort |
| 1 | cluster_rpm_normal |
| 2 | cluster_rpm_eco |
| 3 | cluster_rpm_sport |
| 4 | cluster_rpm_sport_plus |
| 5 | cluster_rpm_smart |
| 6 | cluster_rpm_custom |
| 7 | cluster_rpm_auto_terrain |
| 8 | cluster_rpm_snow |
| 9 | cluster_rpm_mud |
| 10 | cluster_rpm_sand |
| 11 | cluster_rpm_comfortrear |
| 12 | cluster_rpm_my_drivemode |

### usm_cluster_set_content_vol_item

| Value | Name |
| --- | --- |
| 1 | cluster_gear_position_popup |
| 2 | cluster_wiper_lights_display |
| 3 | cluster_traffic_info |
| 4 | cluster_icy_road_warning |
| 5 | cluster_voice_guidance_volume |
| 6 | cluster_welcome_sound |
| 7 | cluster_speed_odometer_subscale |
| 8 | cluster_theme_status |
| 9 | cluster_theme_auto_set_status |
| 11 | cluster_auto_stop_timer_reset_status |

### usm_convenience_set_etc_item

| Value | Name |
| --- | --- |
| 1 | convenience_steering_easy_access |
| 2 | convenience_seat_easy_access |
| 3 | convenience_rear_occupant_alert |
| 4 | convenience_enable_on_door_unlock |
| 5 | convenience_enable_on_driver_approach |
| 6 | convenience_wireless_charging_system_front |
| 7 | convenience_wireless_charging_system_rear |
| 8 | convenience_automatic_controlbefore_tunnel |
| 12 | convenience_auto_rear_wiper |
| 13 | convenience_seat_easy_access_up_down |
| 14 | convenience_secondary_battery_saver |
| 15 | convenience_power_auto_off_time |
| 16 | convenience_advanced_anti_theft |
| 17 | convenience_enable_on_door_driver |

### usm_driver_assi_set_drassi_item

| Value | Name |
| --- | --- |
| 1 | assistance_leading_vehicle_departure_notice |
| 2 | assistance_lane_following |
| 3 | assistance_highway_driving |
| 4 | assistance_highway_auto_speed_zone_slowdown |
| 5 | assistance_highway_auto_curve_zone_slowdown |
| 6 | assistance_speed_limit_display |
| 7 | assistance_speed_limit_offset |
| 8 | assistance_speed_limit_auto_speed_change |
| 9 | assistance_speed_limit_status |
| 31 | assistance_speed_limit_offset_1f |
| 42 | assistance_speed_limit_cntry_set |
| 43 | assistance_speed_limit_cntry_toggle_set |
| 45 | assistance_speed_limit_status2 |

### usm_driver_assi_set_etc_item

| Value | Name |
| --- | --- |
| 0 | assistance_scc_status |
| 1 | assistance_scc_acceleration |
| 2 | assistance_scc_distance |
| 3 | assistance_scc_reaction_speed |
| 4 | assistance_scc_reset |
| 5 | assistance_forward_cross_traffic_safety |
| 6 | assistance_highway_lane_change_assist |
| 7 | assistance_driving_safety_auto_of_fin_n_drive_mode |
| 8 | assistance_parking_safety_on_off |
| 9 | assistance_auto_n_mod_sta |
| 10 | assistance_forward_side_safety |
| 11 | assistance_lane_safety_assist_new_ldw |
| 12 | assistance_blind_spot_safety_warning_sound |

### usm_driver_assi_set_safety_item

| Value | Name |
| --- | --- |
| 1 | assistance_forward_safetywarning |
| 2 | assistance_lane_safety |
| 3 | assistance_blind_spot_safety_view |
| 4 | assistance_blind_spot_safety_safe_exit_assist |
| 5 | assistance_blind_spot_safety_rear_cross_traffic |
| 6 | assistance_blind_spot_safety_warning |
| 7 | assistance_blind_spot_safety_on_off |
| 8 | assistance_parking_distance_warning |
| 9 | assistance_parking_safety |
| 10 | assistance_svm_auto_on_off |
| 11 | assistance_driver_attention_warning_on_off |
| 12 | assistance_leading_vehicle_departure_alert |
| 13 | assistance_highway_auto_speed_zone_slowdown_hcu |
| 14 | assistance_forward_safety_on_offin_n_mode |
| 16 | assistance_blind_spot_safety_safe_exit_assist_new |
| 17 | assistance_blind_spot_safety_safe_exit_warning |
| 19 | assistance_forward_cross_assistance |
| 20 | assistance_forward_cross_traffic_safety_assist_new |
| 21 | assistance_forward_side_safety_assist_new |
| 22 | assistance_lane_safety_assist_new |
| 23 | assistance_blind_spot_cross_assistance |
| 24 | assistance_blind_spot_safety_exit_assistance_new |
| 25 | assistance_blind_spot_safety_warning_assist_new |
| 26 | assistance_forward_safety_warning_timing |
| 27 | assistance_blind_spot_safety_view_new |
| 33 | assistance_pedal_misapplication_safety_assist |

### usm_drtk_set_item

| Value | Name |
| --- | --- |
| 1 | door_auto_lock |
| 2 | door_auto_unlock |
| 3 | door_power_trunk |
| 4 | door_smart_trunk |
| 5 | door_power_trunk_speed |
| 6 | door_two_press_unlock |
| 7 | door_walk_away_lock |
| 8 | door_approach_unlock |
| 9 | door_horn_feedback |
| 10 | door_trunk_opening_height |
| 11 | door_trunk_opening_speed_warning |
| 15 | door_trunk_away_close |
| 16 | door_smart_sliding_door |
| 17 | door_auto_lock2 |

### usm_eco_vehicle_item

| Value | Name |
| --- | --- |
| 1 | coasting_guide |
| 2 | coasting_guide_sound |
| 3 | start_coasting |
| 4 | smart_regeneration |
| 5 | charging_connector_locking_mode |
| 6 | vess_control |
| 7 | green_zone_drive |
| 8 | charging_connector_locking_mode_type |
| 9 | vess_guide_mode_level_state |
| 10 | i_pedal |
| 11 | tow_weight |
| 12 | oil_change_reminder_reset |

### usm_light_set_lamp_item

| Value | Name |
| --- | --- |
| 1 | lights_one_touch_turn_signal |
| 2 | lights_sequential_turn_lamp |
| 3 | lights_headlight_delay |
| 4 | lights_travel_mode |
| 5 | lights_proximity_sensor |
| 6 | lights_high_beam_assist |
| 7 | lights_intelligent_front_lighting_system |
| 8 | lights_ambient_light_bright_only |
| 9 | lights_ambient_fade_in_out |
| 10 | lights_ambient_ai_voice |
| 11 | lights_ambient_illumi_sta |

### usm_seat_2nd_reg_l_item

| Value | Name |
| --- | --- |
| 0 | seat_back_recline_rlpsurl_slider_fwd_sw |
| 1 | seat_back_recline_rlpsurl_slider_bwd_sw |
| 2 | seat_back_recline_rlpsurl_rcl_fwd_sw |
| 3 | seat_back_recline_rlpsurl_rcl_bwd_sw |
| 4 | seat_back_recline_rlpsurl_tilt_up_sw |
| 5 | seat_back_recline_rlpsurl_tilt_down_sw |
| 6 | seat_back_recline_rlpsurl_leg_sup_fwd_sw |
| 7 | seat_back_recline_rlpsurl_leg_sup_bwd_sw |
| 8 | seat_back_recline_rlpsurl_leg_sup_up_sw |
| 9 | seat_back_recline_rlpsurl_leg_sup_down_sw |
| 10 | seat_back_recline_rlpsurl_hrest_up_sw |
| 11 | seat_back_recline_rlpsurl_hrest_down_sw |
| 12 | seat_back_recline_rlpsurl_hrest_fwd_sw |
| 13 | seat_back_recline_rlpsurl_hrest_bwd_sw |
| 14 | seat_back_recline_rlpsurl_one_tch_n_value |

### usm_seat_2nd_reg_r_item

| Value | Name |
| --- | --- |
| 0 | seat_back_recline_rrpsurr_slider_fwd_sw |
| 1 | seat_back_recline_rrpsurr_slider_bwd_sw |
| 2 | seat_back_recline_rrpsurr_rcl_fwd_sw |
| 3 | seat_back_recline_rrpsurr_rcl_bwd_sw |
| 4 | seat_back_recline_rrpsurr_tilt_up_sw |
| 5 | seat_back_recline_rrpsurr_tilt_down_sw |
| 6 | seat_back_recline_rrpsurr_leg_sup_fwd_sw |
| 7 | seat_back_recline_rrpsurr_leg_sup_bwd_sw |
| 8 | seat_back_recline_rrpsurr_leg_sup_up_sw |
| 9 | seat_back_recline_rrpsurr_leg_sup_down_sw |
| 10 | seat_back_recline_rrpsurr_hrest_up_sw |
| 11 | seat_back_recline_rrpsurr_hrest_down_sw |
| 12 | seat_back_recline_rrpsurr_hrest_fwd_sw |
| 13 | seat_back_recline_rrpsurr_hrest_bwd_sw |
| 14 | seat_back_recline_rrpsurr_one_tch_n_value |

### usm_userprofile_setting_item

| Value | Name |
| --- | --- |
| 0 | check_nfc_support |
| 1 | digit_key_enable_n_value |
| 2 | owner_phone_n_value |
| 3 | nfc_card1_n_value |
| 4 | nfc_card2_n_value |
| 5 | digital_key_menu_exit |
| 6 | phone_paring_n_value |
| 7 | profile_id_nvalue |
| 8 | ims_profile_n_value |
| 9 | profile_id_rvalue |

### vehicle

| Value | Name |
| --- | --- |
| 0 | ckpe23 |
| 2 | dn823 |
| 4 | dn823hev |
| 5 | neev23 |
| 10 | ospe23 |
| 13 | tm23 |
| 15 | tmhev23 |
| 16 | tmphev23 |
| 20 | cn723 |
| 21 | cn7hev23 |
| 54 | neev23se |
| 83 | sk3 |
| 84 | sk3ev |
| 87 | jsn |
| 88 | tlfl |
| 99 | on |
| 101 | adpe |
| 102 | lx2 |
| 103 | sq |
| 110 | dn8 |
| 114 | oshev |
| 115 | dn8hev |
| 116 | dn8phev |
| 122 | sp2i |
| 126 | aepeev |
| 127 | aepehev |
| 128 | aepephev |
| 130 | depehev |
| 131 | depephev |
| 133 | osev20 |
| 134 | ygpe |
| 135 | ygpehev |
| 136 | dl3 |
| 137 | dl3hev |
| 140 | qlcpe |
| 141 | bdc |
| 142 | bdcphev |
| 143 | igpe |
| 144 | igpehev |
| 147 | sqcev |
| 148 | adfl |
| 149 | hmpe2 |
| 150 | mq4 |
| 151 | mq4hev |
| 152 | adipe |
| 154 | tl20my |
| 155 | cn7 |
| 157 | cn7hev |
| 158 | bi3 |
| 159 | tam20 |
| 161 | jape |
| 162 | nx4 |
| 163 | nx4hev |
| 164 | ka4 |
| 165 | ybpe |
| 167 | ckpe |
| 168 | de20ev |
| 169 | csev |
| 170 | bdcev |
| 171 | pdenpe |
| 172 | gzfl |
| 173 | tmfl |
| 174 | tmhev |
| 175 | tmphev |
| 177 | ikfl |
| 178 | qx20my |
| 179 | csfl |
| 180 | nx4phev |
| 181 | mq4_p_22 |
| 182 | ospe |
| 183 | hm21 |
| 185 | qy |
| 186 | sk321 |
| 187 | sk3ev21 |
| 188 | us4 |
| 189 | neev |
| 190 | gl3 |
| 191 | gl3hev |
| 192 | osn_pe |
| 193 | su2b |
| 194 | ospeev |
| 195 | ospehev |
| 196 | cv |
| 197 | qx21 |
| 198 | sp2_21 |
| 199 | bdpe |
| 200 | de_e_22 |
| 201 | de_h_22 |
| 202 | de_p_22 |
| 203 | sg2_h |
| 204 | cvev |
| 205 | qx21my |
| 206 | nq5 |
| 207 | nq5_h |
| 208 | sg2_p |
| 209 | nq5_p |
| 210 | cn7n |
| 211 | ax1 |
| 214 | sp2_22 |
| 215 | nx4ob |
| 216 | sk3_22 |
| 217 | sk3_e_22 |
| 218 | ky1 |
| 219 | dn8_22 |
| 220 | dn8_h_22 |
| 221 | dl3_22 |
| 222 | dl3_h_22 |
| 223 | mq4_22 |
| 224 | mq4_h_22 |
| 225 | igpe_22 |
| 226 | igpe_h_22 |
| 227 | on_22 |
| 228 | gz_22 |
| 229 | sg2_e |
| 230 | hr_e_22 |
| 231 | pu_e |
| 232 | ce_e |
| 233 | lx2pe |
| 234 | tam_22 |
| 235 | jape_22 |
| 236 | igpe_21 |
| 237 | igpe_h_21 |
| 238 | ka4_22 |
| 239 | ckpe_22 |
| 240 | tm_22 |
| 241 | tm_h_22 |
| 242 | hmpe2_22 |
| 250 | deevpbv |

## Messages from micom

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Variant code

cmd `0x17`, length ≥ 13 · 🟡 code

> micom firmware 0x0117 handler; 61 S5W_M micom builds in emulation (en/ko, country 01/00); EV6 V015.012 automotive-service SystemService.onVariantCode/sendVariantCodeSave, automotive VariantCoding tables

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| Vehicle | byte 0 |  | vehicle |
| Country | byte 1 |  | country |
| Navigation | byte 2 bits 7 |  |  |
| Modem | byte 2 bits 6 |  |  |
| Internal amp | byte 2 bits 5 |  |  |
| Rear monitor | byte 2 bits 4 |  |  |
| Radio region | byte 2 bits 3:1 |  | radio_region |
| DMB | byte 2 bits 0 |  |  |
| RHD | byte 3 bits 7 |  |  |
| Limo | byte 3 bits 6 |  |  |
| External amp | byte 3 bits 5 |  | external_amp |
| Camera | byte 3 bits 4:3 |  | camera |
| Advanced cluster | byte 3 bits 2 |  |  |
| HUD | byte 3 bits 1 |  |  |
| Rear USB | byte 3 bits 0 |  |  |
| RRC | byte 4 bits 7 |  |  |
| CDC | byte 4 bits 6 |  |  |
| ISDB | byte 4 bits 5 |  |  |
| HD Radio | byte 4 bits 4 |  |  |
| CMMB | byte 4 bits 3 |  |  |
| Internal CDP | byte 4 bits 2 |  |  |
| External CDP | byte 4 bits 1 |  |  |
| Telematics | byte 4 bits 0 |  |  |
| Diranarom | byte 5 bits 7 |  |  |
| DAB | byte 5 bits 6 |  |  |
| HU type | byte 5 bits 5 |  | hu_type |
| Camera mode | byte 5 bits 4 |  | camera_mode |
| GPS | byte 5 bits 3 |  |  |
| Ext CDP feature | byte 5 bits 2 |  |  |
| Sub board | byte 5 bits 1 |  |  |
| RDS | byte 5 bits 0 |  |  |
| DVD region | byte 6 |  | dvd_region |
| Language | byte 7 | str |  |
| CPU variant 9 | byte 9 |  |  |
| CPU variant 10 | byte 10 |  |  |
| CPU variant 11 | byte 11 |  |  |
| ADM | byte 12 |  | adm |

#### Module versions

cmd `0x74`, length ≥ 96 · 🟡 code

> EV6 V015.011 HKMC_EngineerMode VersionModule: registerCallback("MicomDataSVM", 0x8a), onEvent accepts func 0x8174 with 42+ bytes (parser needs 96), parsed by g([B); labels from res string ver_module_*; never captured

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| HUD | byte 0 | str |  |
| Cluster | byte 7 | str |  |
| PSM | byte 14 | str |  |
| APSM | byte 17 | str |  |
| IBU | byte 20 | str |  |
| WPC | byte 23 | str |  |
| RWPC | byte 26 | str |  |
| IAU | byte 29 | str |  |
| DVRS | byte 32 | str |  |
| DATC a | byte 35 | str |  |
| RVM 0 | byte 38 |  |  |
| RVM 1 | byte 39 |  |  |
| AVM 0 | byte 40 |  |  |
| AVM 1 | byte 41 |  |  |
| SCM | byte 42 | str |  |
| VESS a 0 | byte 45 |  |  |
| VESS a 1 | byte 46 |  |  |
| ADP a 0 | byte 47 |  |  |
| ADP a 1 | byte 48 |  |  |
| ADP a 2 | byte 49 |  |  |
| ADP a 3 | byte 50 |  |  |
| ADP a 4 | byte 51 |  |  |
| MKBD 0 | byte 52 |  |  |
| MKBD 1 | byte 53 |  |  |
| MKBD 2 | byte 54 |  |  |
| AMP Binary 0 | byte 55 |  |  |
| AMP Binary 1 | byte 56 |  |  |
| AMP Binary 2 | byte 57 |  |  |
| VESS Binary 0 | byte 58 |  |  |
| VESS Binary 1 | byte 59 |  |  |
| ADP Binary 0 | byte 60 |  |  |
| ADP Binary 1 | byte 61 |  |  |
| ADP Binary 2 | byte 62 |  |  |
| FR_CMR 0 | byte 63 |  |  |
| FR_CMR 1 | byte 64 |  |  |
| ADAS_DRV 0 | byte 65 |  |  |
| ADAS_DRV 1 | byte 66 |  |  |
| HCU | byte 67 |  |  |
| ECS 0 | byte 68 |  |  |
| ECS 1 | byte 69 |  |  |
| TCU | byte 70 | str |  |
| SML 0 | byte 73 |  |  |
| SML 1 | byte 74 |  |  |
| Amp maker | byte 75 |  | amp_maker |
| VCU | byte 76 |  |  |
| AMP 0 | byte 77 |  |  |
| AMP 1 | byte 78 |  |  |
| AMP 2 | byte 79 |  |  |
| ADP b 0 | byte 80 |  |  |
| ADP b 1 | byte 81 |  |  |
| ADP b 2 | byte 82 |  |  |
| RRC 0 | byte 83 |  |  |
| RRC 1 | byte 84 |  |  |
| RDC | byte 85 | str |  |
| DATC b | byte 88 | str |  |
| VESS b 0 | byte 90 |  |  |
| VESS b 1 | byte 91 |  |  |
| VESS b 2 | byte 92 |  |  |
| VESS b 3 | byte 93 |  |  |
| VESS b 4 | byte 94 |  |  |
| VESS b 5 | byte 95 |  |  |

#### Version info

cmd `0x16`, length ≥ 86 · 🟡 code

> EV6 V015.011 automotive EngineeringModeVersion.checkVersion; EngineeringModeService.onVersion; SystemService func 0x8116 -> onVersion; HKMC_EngineerMode MicomVersionInfo (indices 1, 4, 5, 8); never captured. Payload bytes 86-89 (after the HD module) are not a field: in 134 of 208 emulated builds the cmd 0x16 handler zeroes them (memset of 4), in the other 74 it never writes them, so they carry whatever the reused reply buffer held (0xffffffff, 0x14 or 0x15, differing between requests in one session); do not read them

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| Board HW | byte 0 |  |  |
| Board HW 1 | byte 1 |  |  |
| Board HW 2 | byte 2 |  |  |
| Micom vehicle | byte 3 |  | vehicle |
| Micom region | byte 4 |  | country |
| Micom number | byte 5 | u16 |  |
| Micom build date | byte 7 | str |  |
| MM CAN DB 0 | byte 18 |  |  |
| MM CAN DB 1 | byte 19 |  |  |
| MM CAN DB 2 | byte 20 |  |  |
| MM CAN DB 3 | byte 21 |  |  |
| Body CAN DB 0 | byte 22 |  |  |
| Body CAN DB 1 | byte 23 |  |  |
| Body CAN DB 2 | byte 24 |  |  |
| Body CAN DB 3 | byte 25 |  |  |
| External amp 0 | byte 26 |  |  |
| External amp 1 | byte 27 |  |  |
| External amp tuning 0 | byte 28 |  |  |
| External amp tuning 1 | byte 29 |  |  |
| External monitor 0 | byte 30 |  |  |
| External monitor 1 | byte 31 |  |  |
| External CD 0 | byte 32 |  |  |
| External CD 1 | byte 33 |  |  |
| Audio DSP tuning | byte 34 | str |  |
| Radio DSP tuning | byte 42 | str |  |
| HD module | byte 50 | str |  |

#### Part number

cmd `0x99`, length ≥ 1 · 🟡 code

> EV6 V015.011 SystemService\$MicomEventHandler SYS_PART_NUMBER_M_RESP: new String(data, US-ASCII) -> sys.product.partnumber

| Field | At | Type |
| --- | --- | --- |
| Part number | byte 0 | str |

```mermaid
packet-beta
0-7: "Part number"
```

#### Vehicle trim

cmd `0x75`, length ≥ 1 · 🟡 code

> EV6 V015.011 SystemService func 0x8175 -> InitialCarInfo.setVehicleTrimInfo, USMService/BlackScreenService readers

| Field | At |
| --- | --- |
| Trim | byte 0 |

```mermaid
packet-beta
0-7: "Trim"
```

#### Front/rear camera status

cmd `0x04`, length ≥ 1 · 🟡 code

> SYS_FRONT_REAR_CAMERA_STATUS_M 0x8104 -> onFRCameraStatus

| Field | At | Enum |
| --- | --- | --- |
| Camera | byte 0 | camera_status |

```mermaid
packet-beta
0-7: "Camera"
```

#### Distance to empty

cmd `0x2a`, length ≥ 3 · 🟡 code

> SYS_DISTANCE_TO_EMPTY_STATUS_M 0x812a -> onDTEInfoChanged(unit, bytesToInt(data, 1, 2))

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| Unit | byte 0 |  | trip_unit |
| Distance | byte 1 | u16 |  |

```mermaid
packet-beta
0-7: "Unit"
8-23: "Distance"
```

#### Ambient temperature (C)

cmd `0x2b`, length ≥ 1 · 🟡 code

> SYS_AMBIENT_TEMP_C_STATUS_M 0x812b -> onAmbientCelciusTempChanged; scaling not read

| Field | At |
| --- | --- |
| Temperature | byte 0 |

```mermaid
packet-beta
0-7: "Temperature"
```

#### Ambient temperature (F)

cmd `0x2c`, length ≥ 1 · 🟡 code

> SYS_AMBIENT_TEMP_F_STATUS_M 0x812c -> onAmbientFahrenheitTempChanged; scaling not read

| Field | At |
| --- | --- |
| Temperature | byte 0 |

```mermaid
packet-beta
0-7: "Temperature"
```

### 02 85 ?? 82



#### Audio error log, FRAM

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 0 TYPE_FRAM; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_fram_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

#### Audio error log, CAN

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 1 TYPE_CAN; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_can_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

#### Audio error log, internal amp

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 2 TYPE_INTERNAL_AMP; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_internal_amp_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

#### Audio error log, external amp

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 3 TYPE_EXTERNAL_AMP; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_external_amp_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

#### Audio error log, DSP

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 4 TYPE_DSP; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_dsp_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

#### Audio error log, voice DSP

cmd `0x1a`, length 2 · 🟡 code

> stock MicomAudioService AUDIO_ERROR_LOG 0x821A -> handleErrorLog -> onSoundError(type, code), type 100 TYPE_VOICE_DSP; codes MicomAudioManagerConstant.SoundErrorCode

| Field | At | Enum |
| --- | --- | --- |
| Error | byte 1 | audio_voice_dsp_error |

```mermaid
packet-beta
0-7: "?"
8-15: "Error"
```

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Vehicle warning

cmd `0x34`, length ≥ 2 · 🟡 code

> SYS_VEHICLE_WARNING_M 0x8134 -> onVehicleWarningStatus(b0, b1); meaning not read

| Field | At |
| --- | --- |
| Warning 0 | byte 0 |
| Warning 1 | byte 1 |

```mermaid
packet-beta
0-7: "Warning 0"
8-15: "Warning 1"
```

#### IGN3 status

cmd `0x35`, length ≥ 1 · 🟡 code

> SYS_IGN3_STATUS_M 0x8135: 1 is on -> onIGNStatus

| Field | At | Type |
| --- | --- | --- |
| On | byte 0 | bool |

```mermaid
packet-beta
0-7: "On"
```

#### DCT warning

cmd `0x38`, length ≥ 1 · 🟡 code

> SYS_DCT_WARNING_M 0x8138 -> onDctWarning

| Field | At | Enum |
| --- | --- | --- |
| Warning | byte 0 | dct_warning |

```mermaid
packet-beta
0-7: "Warning"
```

#### HVAC type

cmd `0x3a`, length ≥ 1 · 🟡 code

> SYS_HVAC_TYPE_M 0x813a: stock keeps it in persist.sys.hvactype

| Field | At | Enum |
| --- | --- | --- |
| Type | byte 0 | hvac_type |

```mermaid
packet-beta
0-7: "Type"
```

#### Fuel type

cmd `0x3b`, length ≥ 1 · 🟡 code

> SYS_FUEL_TYPE_M 0x813b -> SystemService.getFuelType

| Field | At | Enum |
| --- | --- | --- |
| Type | byte 0 | fuel_type |

```mermaid
packet-beta
0-7: "Type"
```

#### FSOC check result

cmd `0x59`, length ≥ 2 · 🟡 code

> SYS_FSOC_M_RESP 0x8159 -> broadcast com.mobis.action.FSOC_CHECK_RESULT with extras FSOC_CHECK_RESULT and BSOC_CHECK_RESULT; answer to fsoc request 0x0159

| Field | At |
| --- | --- |
| FSOC result | byte 0 |
| BSOC result | byte 1 |

```mermaid
packet-beta
0-7: "FSOC result"
8-15: "BSOC result"
```

#### Eco coasting status

cmd `0x5c`, length ≥ 1 · 🟡 code

> SYS_ECO_COASTING_STATUS_M_RESP 0x815c -> SystemService.getEcoCoastingStatus

| Field | At |
| --- | --- |
| Status | byte 0 |

```mermaid
packet-beta
0-7: "Status"
```

#### Terrain mode

cmd `0x64`, length ≥ 2 · 🟡 code

> SYS_TERRAIN_MODE_M 0x8164 -> broadcast com.mobis.action.TERRAIN_MODE_STATUS (terrainMode, support: byte 1 > 0)

| Field | At | Type |
| --- | --- | --- |
| Mode | byte 0 |  |
| Supported | byte 1 | bool |

```mermaid
packet-beta
0-7: "Mode"
8-15: "Supported"
```

#### WPC status

cmd `0x70`, length ≥ 1 · 🟡 code

> SYS_WPCWARNING_M_RESP 0x8170 -> broadcast com.mobis.intent.action.WPC_STATUS_CHANGED (WPC_STATUS); answer to wpc request 0x0170

| Field | At |
| --- | --- |
| Status | byte 0 |

```mermaid
packet-beta
0-7: "Status"
```

#### Class status

cmd `0x98`, length ≥ 1 · 🟡 code

> SYS_CLASS_STA_M_RESP 0x8198 -> onClassStatus(byteToInt(b0)); answer to class request 0x0198

| Field | At |
| --- | --- |
| Class | byte 0 |

```mermaid
packet-beta
0-7: "Class"
```

### 01 8a ?? 81



#### SYS_DRV_CUSTOM_MODE_2_M_RESP

cmd `0x87`, length ≥ 14 · 🟡 code

> stock SystemService constant SYS_DRV_CUSTOM_MODE_2_M_RESP; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| SYS_DRV_CUSTOM_MODE_2_M_RESP byte 8 | byte 8 |
| SYS_DRV_CUSTOM_MODE_2_M_RESP byte 9 | byte 9 |

```mermaid
packet-beta
0-63: "?"
64-71: "SYS_DRV_CUSTOM_MODE_2_M_RESP byte 8"
72-79: "SYS_DRV_CUSTOM_MODE_2_M_RESP byte 9"
```

#### SYS_IGN_AUTO_OFF_WARN_STATUS_M

cmd `0x88`, length ≥ 1 · 🟡 code

> stock SystemService constant SYS_IGN_AUTO_OFF_WARN_STATUS_M; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| SYS_IGN_AUTO_OFF_WARN_STATUS_M | byte 0 |

```mermaid
packet-beta
0-7: "SYS_IGN_AUTO_OFF_WARN_STATUS_M"
```

#### SYS_DRV_NEW_MY_DRV_MODE_M_RESP

cmd `0x8a`, length ≥ 6 · 🟡 code

> stock SystemService constant SYS_DRV_NEW_MY_DRV_MODE_M_RESP; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 0 | byte 0 |
| SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 1 | byte 1 |
| SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 2 | byte 2 |

```mermaid
packet-beta
0-7: "SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 0"
8-15: "SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 1"
16-23: "SYS_DRV_NEW_MY_DRV_MODE_M_RESP byte 2"
```

### 0d 8f ?? 8d



#### HANDSHAKING_RX_SIG

cmd `0x2e`, length ≥ 16 · 🟡 code

> stock Navigation constant HANDSHAKING_RX_SIG; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| HANDSHAKING_RX_SIG | byte 0 |

```mermaid
packet-beta
0-7: "HANDSHAKING_RX_SIG"
```

#### NSCC_C_REQ

cmd `0x41`, length ≥ 1 · 🟡 code

> stock Navigation constant NSCC_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| NSCC_C_REQ | byte 0 |

```mermaid
packet-beta
0-7: "NSCC_C_REQ"
```

#### DAW_WRN_C_REQ

cmd `0x44`, length ≥ 1 · 🟡 code

> stock Navigation constant DAW_WRN_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| DAW_WRN_C_REQ | byte 0 |

```mermaid
packet-beta
0-7: "DAW_WRN_C_REQ"
```

#### HDA_LINE_NUM_VAL_C_REQ

cmd `0x45`, length ≥ 2 · 🟡 code

> stock Navigation constant HDA_LINE_NUM_VAL_C_REQ; the EV6 firmware sends it in emulation when its CAN input changes

| Field | At |
| --- | --- |
| HDA_LINE_NUM_VAL_C_REQ | byte 0 |

```mermaid
packet-beta
0-7: "HDA_LINE_NUM_VAL_C_REQ"
```

### 11 92 ?? 91



#### USM_UserProfile_Rx_NFC_0_Short_M PHONEPAIRINGRVALUE

cmd `0x16`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_0_Short_M, item 1 PHONEPAIRINGRVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 1 bits 0..1 changes

| Field | At |
| --- | --- |
| PHONEPAIRINGRVALUE | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "PHONEPAIRINGRVALUE"
```

#### USM_UserProfile_Rx_NFC_0_Short_M NFC_SUPPORT_RESULT

cmd `0x16`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_0_Short_M, item 4 NFC_SUPPORT_RESULT (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 0 bits 0..1 changes

| Field | At |
| --- | --- |
| NFC_SUPPORT_RESULT | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "NFC_SUPPORT_RESULT"
```

#### USM_UserProfile_Rx_NFC_0_Short_M OWNER_PHONERVALUE

cmd `0x16`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_0_Short_M, item 7 OWNER_PHONERVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 3 bits 2..3 changes

| Field | At |
| --- | --- |
| OWNER_PHONERVALUE | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "OWNER_PHONERVALUE"
```

#### USM_UserProfile_Rx_NFC_0_Short_M DIGITALKEYENABLERVALUE

cmd `0x16`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_0_Short_M, item 8 DIGITALKEYENABLERVALUE (USM\$NFC0_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| DIGITALKEYENABLERVALUE | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "DIGITALKEYENABLERVALUE"
```

#### USM_UserProfile_Rx_NFC_1_Short_M IDRVALUE

cmd `0x18`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_1_Short_M, item 2 IDRVALUE (USM\$NFC1_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 1 bits 2..5 changes

| Field | At |
| --- | --- |
| IDRVALUE | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "IDRVALUE"
```

#### USM_UserProfile_Rx_NFC_1_Short_M DIGITALKEYGUIDE

cmd `0x18`, length ≥ 2 · 🟡 code

> stock USM_UserProfile_Rx_NFC_1_Short_M, item 4 DIGITALKEYGUIDE (USM\$NFC1_SHORT); the EV6 firmware sends it in emulation when CAN 0x434 byte 2 bits 0..3 changes

| Field | At |
| --- | --- |
| DIGITALKEYGUIDE | byte 1 |

```mermaid
packet-beta
0-7: "?"
8-15: "DIGITALKEYGUIDE"
```

#### USM_HUD_SET_Disp_Ctrl_M_RESP

cmd `0x02`, length ≥ 4 · 🟡 code

> stock USM\$ table HUDDisplayControl; the EV6 firmware answers its request (0x1102) in emulation with 4 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| HEIGHT | byte 1 | invalid 250 |
| ROTATION | byte 2 | invalid 250 |
| BRIGHTNESS | byte 3 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "HEIGHT"
16-23: "ROTATION"
24-31: "BRIGHTNESS"
```

#### USM_HUD_SET_Content_Selection_M_RESP

cmd `0x03`, length ≥ 8 · 🟡 code

> stock USM\$ table HUDContentSelection; the EV6 firmware answers its request (0x1103) in emulation with 8 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| TURNBYTURN | byte 1 | invalid 250 |
| TRAFFICINFO | byte 2 | invalid 250 |
| DRIVINGASSISTINFO | byte 3 | invalid 250 |
| LANESAFETYINFO | byte 4 | invalid 250 |
| BLINDSPOTSAFETYINFO | byte 6 | invalid 250 |
| AVINFO | byte 7 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "TURNBYTURN"
16-23: "TRAFFICINFO"
24-31: "DRIVINGASSISTINFO"
32-39: "LANESAFETYINFO"
40-47: "?"
48-55: "BLINDSPOTSAFETYINFO"
56-63: "AVINFO"
```

#### USM_HUD_SET_Speed_Odometer_M_RESP

cmd `0x04`, length ≥ 3 · 🟡 code

> stock USM\$ table HUDSpeedOdometer; the EV6 firmware answers its request (0x1104) in emulation with 3 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| SPEEDNUMBERSIZE | byte 1 | invalid 250 |
| SPEEDCOLOR | byte 2 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "SPEEDNUMBERSIZE"
16-23: "SPEEDCOLOR"
```

#### USM_Driver_Assi_SET_DrAssi_M_RESP

cmd `0x06`, length ≥ 15 · 🟡 code

> stock USM\$ table DriverAssist; the EV6 firmware answers its request (0x1106) in emulation with 15 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| LEADINGVEHICLEDEPARTURENOTICE | byte 1 | invalid 250 |
| LANEFOLLOWING | byte 2 | invalid 250 |
| HIGHWAYDRIVING | byte 3 | invalid 250 |
| HIGHWAYAUTOSPEEDZONESLOWDOWN | byte 4 | invalid 250 |
| HIGHWAYAUTOCURVEZONESLOWDOWN | byte 5 | invalid 250 |
| SPEEDLIMITDISPLAY | byte 6 | invalid 250 |
| SPEEDLIMITOFFSET | byte 7 | invalid 250 |
| SPEEDLIMITAUTOSPEEDCHANGE | byte 8 | invalid 250 |
| SPEEDLIMITSTATUS | byte 9 | invalid 250 |
| SPEEDLIMITOFFSETUS | byte 10 | invalid 250 |
| SPEEDLIMITCNTRYCURRENT | byte 11 | invalid 250 |
| SPEEDLIMITCNTRYPREVIOUS | byte 12 | invalid 250 |
| SPEEDLIMITCNTRYVERTYP | byte 13 | invalid 250 |
| SPEEDLIMITSTATUS2 | byte 14 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "LEADINGVEHICLEDEPARTURENOTICE"
16-23: "LANEFOLLOWING"
24-31: "HIGHWAYDRIVING"
32-39: "HIGHWAYAUTOSPEEDZONESLOWDOWN"
40-47: "HIGHWAYAUTOCURVEZONESLOWDOWN"
48-55: "SPEEDLIMITDISPLAY"
56-63: "SPEEDLIMITOFFSET"
64-71: "SPEEDLIMITAUTOSPEEDCHANGE"
72-79: "SPEEDLIMITSTATUS"
80-87: "SPEEDLIMITOFFSETUS"
88-95: "SPEEDLIMITCNTRYCURRENT"
96-103: "SPEEDLIMITCNTRYPREVIOUS"
104-111: "SPEEDLIMITCNTRYVERTYP"
112-119: "SPEEDLIMITSTATUS2"
```

#### USM_Driver_Assi_SET_Warn_M_RESP

cmd `0x07`, length ≥ 15 · 🟡 code

> stock USM\$ table Warning; the EV6 firmware answers its request (0x1107) in emulation with 15 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| DRIVERATTENTIONWARNING | byte 1 | invalid 250 |
| WARNINGTIMING | byte 2 | invalid 250 |
| WARNINGVOLUME | byte 3 | invalid 250 |
| HAPTICWARNING | byte 4 | invalid 250 |
| ICUHAPTICOPTION | byte 5 | invalid 250 |
| SCMHAPTICOPTION | byte 6 | invalid 250 |
| HAPTICWARNINGICU | byte 7 | invalid 250 |
| HAPTICWARNINGSCM | byte 8 | invalid 250 |
| HAPTICWARNINGICUPOPUP | byte 9 | invalid 250 |
| HAPTICWARNINGSCMPOPUP | byte 10 | invalid 250 |
| HAPTICWARNINGPOPUP | byte 11 | invalid 250 |
| FORWARDATTENTIONWARN | byte 12 | invalid 250 |
| LKAWARNINGOFF | byte 13 | invalid 250 |
| LKAWARNINGBEEP | byte 14 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "DRIVERATTENTIONWARNING"
16-23: "WARNINGTIMING"
24-31: "WARNINGVOLUME"
32-39: "HAPTICWARNING"
40-47: "ICUHAPTICOPTION"
48-55: "SCMHAPTICOPTION"
56-63: "HAPTICWARNINGICU"
64-71: "HAPTICWARNINGSCM"
72-79: "HAPTICWARNINGICUPOPUP"
80-87: "HAPTICWARNINGSCMPOPUP"
88-95: "HAPTICWARNINGPOPUP"
96-103: "FORWARDATTENTIONWARN"
104-111: "LKAWARNINGOFF"
112-119: "LKAWARNINGBEEP"
```

#### USM_Driver_Assi_SET_Safety_M_RESP

cmd `0x08`, length ≥ 35 · 🟡 code

> stock USM\$ table Safety; the EV6 firmware answers its request (0x1108) in emulation with 35 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| FORWARDSAFETYWARNING | byte 1 | invalid 250 |
| LANESAFETY | byte 2 | invalid 250 |
| BLINDSPOTSAFETYVIEW | byte 3 | invalid 250 |
| BLINDSPOTSAFETYSAFEEXITASSIST | byte 4 | invalid 250 |
| BLINDSPOTSAFETYREARCROSSTRAFFIC | byte 5 | invalid 250 |
| BLINDSPOTSAFETYWARNING | byte 6 | invalid 250 |
| BLINDSPOTSAFETYONOFF | byte 7 | invalid 250 |
| PARKINGDISTANCEWARNING | byte 8 | invalid 250 |
| PARKINGSAFETY | byte 9 | invalid 250 |
| ADASMENU_SHORTCUT | byte 10 | invalid 250 |
| SVMAUTOONOFF | byte 11 | invalid 250 |
| DRIVERATTENTIONWARNINGONOFF | byte 12 | invalid 250 |
| LEADINGVEHICLEDEPARTUREALERT | byte 13 | invalid 250 |
| PARKINGDISTANCEWARNINGRVALUE | byte 14 | invalid 250 |
| LANESAFETYTYPE | byte 15 | invalid 250 |
| LANESAFETYTYPENEW | byte 16 | invalid 250 |
| HIGHWAYAUTOSPEEDZONESLOWDOWNHCU | byte 17 | invalid 250 |
| FORWARDSAFETYONOFFINNMODE | byte 18 | invalid 250 |
| BLINDSPOTSAFETYREARCROSSTRAFFICNEW | byte 19 | invalid 250 |
| HIGHWAYAUTOSPEEDCHANGE | byte 20 | invalid 250 |
| BLINDSPOTSAFETYREARCROSSTRAFFICRCCA | byte 21 | invalid 250 |
| BLINDSPOTSAFETYSAFEEXITASSISTNEW | byte 22 | invalid 250 |
| BLINDSPOTSAFETYSAFEEXITWARNING | byte 23 | invalid 250 |
| FORWARDCROSSASSISTANCE | byte 24 | invalid 250 |
| BLINDSPOTCROSSASSISTANCE | byte 25 | invalid 250 |
| ADASINHIBIT | byte 26 | invalid 250 |
| BLINDSPOTSAFETYONOFFNEW | byte 27 | invalid 250 |
| FORWARDSAFETYWARNINGTIME | byte 28 | invalid 250 |
| FORWARDCROSSTRAFFICSAFETYNEW | byte 29 | invalid 250 |
| FORWARDSIDESAFETYNEW | byte 30 | invalid 250 |
| LANESAFETYTYPENEW2 | byte 31 | invalid 250 |
| BLINDSAFETYEXITNEW2 | byte 32 | invalid 250 |
| BLINDSAFETYWARNINGNEW2 | byte 33 | invalid 250 |
| PEDALMISAPPLICATIONSAFETYASSIST | byte 34 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "FORWARDSAFETYWARNING"
16-23: "LANESAFETY"
24-31: "BLINDSPOTSAFETYVIEW"
32-39: "BLINDSPOTSAFETYSAFEEXITASSIST"
40-47: "BLINDSPOTSAFETYREARCROSSTRAFFIC"
48-55: "BLINDSPOTSAFETYWARNING"
56-63: "BLINDSPOTSAFETYONOFF"
64-71: "PARKINGDISTANCEWARNING"
72-79: "PARKINGSAFETY"
80-87: "ADASMENU_SHORTCUT"
88-95: "SVMAUTOONOFF"
96-103: "DRIVERATTENTIONWARNINGONOFF"
104-111: "LEADINGVEHICLEDEPARTUREALERT"
112-119: "PARKINGDISTANCEWARNINGRVALUE"
120-127: "LANESAFETYTYPE"
128-135: "LANESAFETYTYPENEW"
136-143: "HIGHWAYAUTOSPEEDZONESLOWDOWNHCU"
144-151: "FORWARDSAFETYONOFFINNMODE"
152-159: "BLINDSPOTSAFETYREARCROSSTRAFFICNEW"
160-167: "HIGHWAYAUTOSPEEDCHANGE"
168-175: "BLINDSPOTSAFETYREARCROSSTRAFFICRCCA"
176-183: "BLINDSPOTSAFETYSAFEEXITASSISTNEW"
184-191: "BLINDSPOTSAFETYSAFEEXITWARNING"
192-199: "FORWARDCROSSASSISTANCE"
200-207: "BLINDSPOTCROSSASSISTANCE"
208-215: "ADASINHIBIT"
216-223: "BLINDSPOTSAFETYONOFFNEW"
224-231: "FORWARDSAFETYWARNINGTIME"
232-239: "FORWARDCROSSTRAFFICSAFETYNEW"
240-247: "FORWARDSIDESAFETYNEW"
248-255: "LANESAFETYTYPENEW2"
256-263: "BLINDSAFETYEXITNEW2"
264-271: "BLINDSAFETYWARNINGNEW2"
272-279: "PEDALMISAPPLICATIONSAFETYASSIST"
```

#### USM_DrTk_SET_M_RESP

cmd `0x09`, length ≥ 22 · 🟡 code

> stock USM\$ table Door; the EV6 firmware answers its request (0x1109) in emulation with 22 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| AUTOLOCK | byte 1 |  | invalid 250 |
| AUTOUNLOCK | byte 2 |  | invalid 250 |
| POWERTRUNK | byte 3 |  | invalid 250 |
| SMARTTRUNK | byte 4 |  | invalid 250 |
| POWERTRUNKSPEED | byte 5 |  | invalid 250 |
| TWOPRESSUNLOCK | byte 6 |  | invalid 250 |
| WALKAWAYLOCK | byte 7 |  | invalid 250 |
| APPROACHUNLOCK | byte 8 |  | invalid 250 |
| HORNFEEDBACK | byte 9 |  | invalid 250 |
| TRUNKOPENINGHEIGHT | byte 10 |  | invalid 250 |
| TRUNKOPENINGSPEEDWARNING | byte 11 |  | invalid 250 |
| AUTODOORLOCKOPTIONINFO | byte 12 |  | invalid 250 |
| TRUNKOPENINGHEIGHTWARNING | byte 13 |  | invalid 250 |
| TRUNKOPTION | byte 14 |  | invalid 250 |
| TRUNKAWAYCLOSE | byte 15 |  | invalid 250 |
| SMARTSLIDINGDOOR | byte 16 |  | invalid 250 |
| AUTOLOCKIBU | byte 17 | auto_lock_mode | invalid 250 |
| AUTOUNLOCKIBU | byte 18 | auto_unlock_mode | invalid 250 |
| TWOPRESSUNLOCKIBU | byte 19 | setting_off_on | invalid 250 |
| AUTODOORLOCKOPTIONINFOIBU | byte 20 |  | invalid 250 |
| AUTOLOCK2 | byte 21 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "AUTOLOCK"
16-23: "AUTOUNLOCK"
24-31: "POWERTRUNK"
32-39: "SMARTTRUNK"
40-47: "POWERTRUNKSPEED"
48-55: "TWOPRESSUNLOCK"
56-63: "WALKAWAYLOCK"
64-71: "APPROACHUNLOCK"
72-79: "HORNFEEDBACK"
80-87: "TRUNKOPENINGHEIGHT"
88-95: "TRUNKOPENINGSPEEDWARNING"
96-103: "AUTODOORLOCKOPTIONINFO"
104-111: "TRUNKOPENINGHEIGHTWARNING"
112-119: "TRUNKOPTION"
120-127: "TRUNKAWAYCLOSE"
128-135: "SMARTSLIDINGDOOR"
136-143: "AUTOLOCKIBU"
144-151: "AUTOUNLOCKIBU"
152-159: "TWOPRESSUNLOCKIBU"
160-167: "AUTODOORLOCKOPTIONINFOIBU"
168-175: "AUTOLOCK2"
```

#### USM_Cluster_SET_Service_M_RESP

cmd `0x0a`, length ≥ 12 · 🟡 code

> stock USM\$ table ClusterService; the EV6 firmware answers its request (0x110a) in emulation with 12 bytes

| Field | At | Type | Enum | Notes |
| --- | --- | --- | --- | --- |
| Item | byte 0 |  |  |  |
| SERVICEREMINDERMODE | byte 1 |  |  | invalid 250 |
| ENABLESERVICEINTERNAL | byte 2 |  | setting_off_on | invalid 250 |
| DISTANCETYPE | byte 4 |  |  | invalid 250 |
| DISTANCE | byte 5 | u24 |  |  |
| DURATIONTYPE | byte 8 |  |  | invalid 250 |
| DURATION | byte 9 |  |  | invalid 250 |
| SERVICEREMINDERUNIT | byte 11 |  |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "SERVICEREMINDERMODE"
16-23: "ENABLESERVICEINTERNAL"
24-31: "?"
32-39: "DISTANCETYPE"
40-63: "DISTANCE"
64-71: "DURATIONTYPE"
72-79: "DURATION"
80-87: "?"
88-95: "SERVICEREMINDERUNIT"
```

#### USM_Cluster_SET_Content_Vol_M_RESP

cmd `0x0c`, length ≥ 12 · 🟡 code

> stock USM\$ table ClusterContent; the EV6 firmware answers its request (0x110c) in emulation with 12 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| GEARPOSITIONPOPUP | byte 1 |  | invalid 250 |
| WIPERLIGHTSDISPLAY | byte 2 |  | invalid 250 |
| TRAFFICINFO | byte 3 |  | invalid 250 |
| ICYROADWARNING | byte 4 | setting_off_on | invalid 250 |
| VOICEGUIDANCEVOLUME | byte 5 |  | invalid 250 |
| WELCOMESOUND | byte 6 | setting_off_on | invalid 250 |
| SPEEDODOMETERSUBSCALE | byte 7 |  | invalid 250 |
| THEMESTATUS | byte 8 |  | invalid 250 |
| THEMECOUNT | byte 9 |  | invalid 250 |
| THEMEAUTOSETSTATUS | byte 10 | setting_off_on | invalid 250 |
| AUTOSTOPTIMERRESETSTATUS | byte 11 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "GEARPOSITIONPOPUP"
16-23: "WIPERLIGHTSDISPLAY"
24-31: "TRAFFICINFO"
32-39: "ICYROADWARNING"
40-47: "VOICEGUIDANCEVOLUME"
48-55: "WELCOMESOUND"
56-63: "SPEEDODOMETERSUBSCALE"
64-71: "THEMESTATUS"
72-79: "THEMECOUNT"
80-87: "THEMEAUTOSETSTATUS"
88-95: "AUTOSTOPTIMERRESETSTATUS"
```

#### USM_Light_SET_Lamp_M_RESP

cmd `0x0d`, length ≥ 15 · 🟡 code

> stock USM\$ table Lights; the EV6 firmware answers its request (0x110d) in emulation with 15 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| ONETOUCHTURNSIGNAL | byte 1 | one_touch_turn_signal | invalid 250 |
| SEQUENTIALTURNLAMP | byte 2 |  | invalid 250 |
| HEADLIGHTDELAY | byte 3 | setting_off_on | invalid 250 |
| TRAVELMODE | byte 4 |  | invalid 250 |
| PROXIMITYSENSOR | byte 5 |  | invalid 250 |
| HIGHBEAMASSIST | byte 6 | setting_off_on | invalid 250 |
| AMBIENTLIGHTDIMMED | byte 7 |  | invalid 250 |
| AMBIENTLIGHTDRIVEMODE | byte 8 |  | invalid 250 |
| LHINTELLIGENTFRONTLIGHTINGSYSTEM | byte 9 |  | invalid 250 |
| RHINTELLIGENTFRONTLIGHTINGSYSTEM | byte 10 |  | invalid 250 |
| AMBIENTLIGHTBRIGHTONLY | byte 11 |  | invalid 250 |
| AMBIENTFADEINOUT | byte 12 |  | invalid 250 |
| AMBIENTAIVOICE | byte 13 |  | invalid 250 |
| AMBIENTILLUMISTA | byte 14 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "ONETOUCHTURNSIGNAL"
16-23: "SEQUENTIALTURNLAMP"
24-31: "HEADLIGHTDELAY"
32-39: "TRAVELMODE"
40-47: "PROXIMITYSENSOR"
48-55: "HIGHBEAMASSIST"
56-63: "AMBIENTLIGHTDIMMED"
64-71: "AMBIENTLIGHTDRIVEMODE"
72-79: "LHINTELLIGENTFRONTLIGHTINGSYSTEM"
80-87: "RHINTELLIGENTFRONTLIGHTINGSYSTEM"
88-95: "AMBIENTLIGHTBRIGHTONLY"
96-103: "AMBIENTFADEINOUT"
104-111: "AMBIENTAIVOICE"
112-119: "AMBIENTILLUMISTA"
```

#### USM_Convenience_SET_ETC_M_RESP

cmd `0x0f`, length ≥ 18 · 🟡 code

> stock USM\$ table ConvenienceEtc; the EV6 firmware answers its request (0x110f) in emulation with 18 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| STEERINGEASYACCESS | byte 1 |  | invalid 250 |
| SEATEASYACCESS | byte 2 | seat_easy_access | invalid 250 |
| REAROCCUPANTALERT | byte 3 |  | invalid 250 |
| ENABLEONDOORUNLOCK | byte 4 | setting_off_on | invalid 250 |
| ENABLEONDRIVERAPPROACH | byte 5 | setting_off_on_unavailable | invalid 250 |
| WIRELESSCHARGINGSYSTEMFRONT | byte 6 | setting_off_on | invalid 250 |
| WIRELESSCHARGINGSYSTEMREAR | byte 7 |  | invalid 250 |
| AUTOMATICCONTROLBEFORETUNNEL | byte 8 |  | invalid 250 |
| TUNNELINDICATE | byte 9 |  | invalid 250 |
| DATCTUNFUNCOFFADS | byte 10 |  | invalid 250 |
| WELCOMEMIRRORLIGHTTITLE | byte 11 |  | invalid 250 |
| AUTOREARWIPER | byte 12 |  | invalid 250 |
| SEATEASYACCESSUPDOWN | byte 13 |  | invalid 250 |
| SECONDARYBATTERYSAVER | byte 14 |  | invalid 250 |
| POWERAUTOOFFTIME | byte 15 |  | invalid 250 |
| ADVANCEDANTITHEFT | byte 16 |  | invalid 250 |
| ENABLEONDOORDRIVER | byte 17 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "STEERINGEASYACCESS"
16-23: "SEATEASYACCESS"
24-31: "REAROCCUPANTALERT"
32-39: "ENABLEONDOORUNLOCK"
40-47: "ENABLEONDRIVERAPPROACH"
48-55: "WIRELESSCHARGINGSYSTEMFRONT"
56-63: "WIRELESSCHARGINGSYSTEMREAR"
64-71: "AUTOMATICCONTROLBEFORETUNNEL"
72-79: "TUNNELINDICATE"
80-87: "DATCTUNFUNCOFFADS"
88-95: "WELCOMEMIRRORLIGHTTITLE"
96-103: "AUTOREARWIPER"
104-111: "SEATEASYACCESSUPDOWN"
112-119: "SECONDARYBATTERYSAVER"
120-127: "POWERAUTOOFFTIME"
128-135: "ADVANCEDANTITHEFT"
136-143: "ENABLEONDOORDRIVER"
```

#### USM_Pwr_Folding_M_RESP

cmd `0x1a`, length ≥ 23 · 🟡 code

> stock USM\$ table PowerFoldingSeat; the EV6 firmware answers its request (0x111a) in emulation with 23 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| LH_FOLDING_POSITION | byte 5 | invalid 250 |
| LH_FOLDING_STATE_POPUP | byte 6 | invalid 250 |
| RH_FOLDING_POSITION | byte 7 | invalid 250 |
| RH_FOLDING_STATE_POPUP | byte 8 | invalid 250 |
| RLPSU_PWRSEATOPT | byte 13 | invalid 250 |
| RRPSU_PWRSEATOPT | byte 14 | invalid 250 |
| RLPSU_PWRSEATPOS | byte 15 | invalid 250 |
| RRPSU_PWRSEATPOS | byte 16 | invalid 250 |
| RLPSU_RCLFWDDIS | byte 17 | invalid 250 |
| RRPSU_RCLFWDDIS | byte 18 | invalid 250 |
| RLPSU_RCLBWDDIS | byte 19 | invalid 250 |
| RRPSU_RCLBWDDIS | byte 20 | invalid 250 |
| RLPSU_RECLINING_STATE_POPUP | byte 21 | invalid 250 |
| RRPSU_RECLINING_STATE_POPUP | byte 22 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-39: "?"
40-47: "LH_FOLDING_POSITION"
48-55: "LH_FOLDING_STATE_POPUP"
56-63: "RH_FOLDING_POSITION"
64-71: "RH_FOLDING_STATE_POPUP"
72-103: "?"
104-111: "RLPSU_PWRSEATOPT"
112-119: "RRPSU_PWRSEATOPT"
120-127: "RLPSU_PWRSEATPOS"
128-135: "RRPSU_PWRSEATPOS"
136-143: "RLPSU_RCLFWDDIS"
144-151: "RRPSU_RCLFWDDIS"
152-159: "RLPSU_RCLBWDDIS"
160-167: "RRPSU_RCLBWDDIS"
168-175: "RLPSU_RECLINING_STATE_POPUP"
176-183: "RRPSU_RECLINING_STATE_POPUP"
```

#### USM_Eco_Vehicle_M_RESP

cmd `0x1b`, length ≥ 20 · 🟡 code

> stock USM\$ table EcoVehicle; the EV6 firmware answers its request (0x111b) in emulation with 20 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| COASTINGGUIDE | byte 1 | invalid 250 |
| COASTINGGUIDESOUND | byte 2 | invalid 250 |
| STARTCOASTING | byte 3 | invalid 250 |
| SMARTREGENERATION | byte 4 | invalid 250 |
| CHARGINGCONNECTORLOCKINGMODE | byte 5 | invalid 250 |
| VESSCONTROL | byte 6 | invalid 250 |
| GREENZONEDRIVE | byte 7 | invalid 250 |
| CHARGINGCONNECTORLOCKINGMODETYPE | byte 8 | invalid 250 |
| CHARGINGCONNECTORLOCKINGMODEVCMSTYPE | byte 9 | invalid 250 |
| CHARGINGCONNECTORLOCKINGMODEVCMS | byte 10 | invalid 250 |
| VESSGUIDEMODESTATE | byte 11 | invalid 250 |
| VESSGUIDEMODELEVELSTATE | byte 12 | invalid 250 |
| VESSSMARTCONTROL | byte 13 | invalid 250 |
| IPEDAL | byte 14 | invalid 250 |
| TOWWEIGHT | byte 15 | invalid 250 |
| OILCHANGEREMINDER_ENABLE | byte 16 | invalid 250 |
| OILCHANGEREMINDER_RATIO | byte 17 | invalid 250 |
| HEVOILCHANGEREMINDER_ENABLE | byte 18 | invalid 250 |
| HEVOILCHANGEREMINDER_RATIO | byte 19 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "COASTINGGUIDE"
16-23: "COASTINGGUIDESOUND"
24-31: "STARTCOASTING"
32-39: "SMARTREGENERATION"
40-47: "CHARGINGCONNECTORLOCKINGMODE"
48-55: "VESSCONTROL"
56-63: "GREENZONEDRIVE"
64-71: "CHARGINGCONNECTORLOCKINGMODETYPE"
72-79: "CHARGINGCONNECTORLOCKINGMODEVCMSTYPE"
80-87: "CHARGINGCONNECTORLOCKINGMODEVCMS"
88-95: "VESSGUIDEMODESTATE"
96-103: "VESSGUIDEMODELEVELSTATE"
104-111: "VESSSMARTCONTROL"
112-119: "IPEDAL"
120-127: "TOWWEIGHT"
128-135: "OILCHANGEREMINDER_ENABLE"
136-143: "OILCHANGEREMINDER_RATIO"
144-151: "HEVOILCHANGEREMINDER_ENABLE"
152-159: "HEVOILCHANGEREMINDER_RATIO"
```

#### USM_RearSeat_H_M_RESP

cmd `0x1c`, length ≥ 7 · 🟡 code

> stock USM\$ table RearSeatHeat; the EV6 firmware answers its request (0x111c) in emulation with 7 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| REARSEATHEATLEFTOPTION | byte 3 | invalid 250 |
| REARSEATHEATRIGHTOPTION | byte 4 | invalid 250 |
| REARSEATHEATLEFTSTATE | byte 5 | invalid 250 |
| REARSEATHEATRIGHTSTATE | byte 6 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-23: "?"
24-31: "REARSEATHEATLEFTOPTION"
32-39: "REARSEATHEATRIGHTOPTION"
40-47: "REARSEATHEATLEFTSTATE"
48-55: "REARSEATHEATRIGHTSTATE"
```

#### USM_HealthCare_M_RESP

cmd `0x20`, length ≥ 4 · 🟡 code

> stock USM\$ table HealthCare; the EV6 firmware answers its request (0x1120) in emulation with 4 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| HEALTHCARE_SET_STATE | byte 1 | invalid 250 |
| HEALTHCARE_SOS_STATE | byte 2 | invalid 250 |
| HEALTHCARE_SOS_REQUEST | byte 3 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "HEALTHCARE_SET_STATE"
16-23: "HEALTHCARE_SOS_STATE"
24-31: "HEALTHCARE_SOS_REQUEST"
```

#### USM_SmartIMS20_M_RESP

cmd `0x21`, length ≥ 7 · 🟡 code

> stock USM\$ table SmartIMS20; the EV6 firmware answers its request (0x1121) in emulation with 7 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| SMARTIMS20_ONOFF | byte 1 | invalid 250 |
| SMARTIMS20_STATUS | byte 2 | invalid 250 |
| SMARTIMS20_1H | byte 3 | invalid 250 |
| SMARTIMS20_2H | byte 4 | invalid 250 |
| SMARTIMS20_ONETOUCHSTRETCH | byte 5 | invalid 250 |
| SMARTIMS20_LUMBARSTABILIZATION | byte 6 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "SMARTIMS20_ONOFF"
16-23: "SMARTIMS20_STATUS"
24-31: "SMARTIMS20_1H"
32-39: "SMARTIMS20_2H"
40-47: "SMARTIMS20_ONETOUCHSTRETCH"
48-55: "SMARTIMS20_LUMBARSTABILIZATION"
```

#### USM_Seat_ETC_M_RESP

cmd `0x22`, length ≥ 3 · 🟡 code

> stock USM\$ table SeatETC; the EV6 firmware answers its request (0x1122) in emulation with 3 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| LATERAL_SEAT_SUPPORT | byte 1 |  | invalid 250 |
| CLIMATE_CONTROL_ECO_MODE | byte 2 | off_on_bit | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "LATERAL_SEAT_SUPPORT"
16-23: "CLIMATE_CONTROL_ECO_MODE"
```

#### USM_HUD_SET_ETC_M_RESP

cmd `0x23`, length ≥ 7 · 🟡 code

> stock USM\$ table HUDEtc; the EV6 firmware answers its request (0x1123) in emulation with 7 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| INSPORTMODE | byte 1 | invalid 250 |
| SPEED | byte 2 | invalid 250 |
| ARLEFTRIGHT | byte 3 | invalid 250 |
| ARVIEW | byte 4 | invalid 250 |
| INSPORTMODE2 | byte 5 | invalid 250 |
| IMSAUTOSAVESTATUS | byte 6 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "INSPORTMODE"
16-23: "SPEED"
24-31: "ARLEFTRIGHT"
32-39: "ARVIEW"
40-47: "INSPORTMODE2"
48-55: "IMSAUTOSAVESTATUS"
```

#### USM_CLU_SET_ETC_M_RESP

cmd `0x24`, length ≥ 6 · 🟡 code

> stock USM\$ table ClusterETC; the EV6 firmware answers its request (0x1124) in emulation with 6 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| CLUSTER_3D_STATUS | byte 1 |  | invalid 250 |
| THEMESTATUSNEW | byte 2 | cluster_theme | invalid 250 |
| CLUSTER_DISPLAY_TYPE | byte 3 |  | invalid 250 |
| CLUSTER_THEME_OPT | byte 4 |  | invalid 250 |
| CLUSTER_ISGTEXT_OPT | byte 5 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "CLUSTER_3D_STATUS"
16-23: "THEMESTATUSNEW"
24-31: "CLUSTER_DISPLAY_TYPE"
32-39: "CLUSTER_THEME_OPT"
40-47: "CLUSTER_ISGTEXT_OPT"
```

#### USM_DrTk_SET_ETC_M_RESP

cmd `0x25`, length ≥ 3 · 🟡 code

> stock USM\$ table DoorETC; the EV6 firmware answers its request (0x1125) in emulation with 3 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| ALLPOWERDOOROPEN | byte 1 |  | invalid 250 |
| REMOTEWINDOW | byte 2 | setting_off_on | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "ALLPOWERDOOROPEN"
16-23: "REMOTEWINDOW"
```

#### USM_SWRC_SET_M_RESP

cmd `0x27`, length ≥ 5 · 🟡 code

> stock USM\$ table SWRC; the EV6 firmware answers its request (0x1127) in emulation with 5 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| STEERINGWHEELHEATINGOPT | byte 1 | invalid 250 |
| STEERINGWHEELHEATINGSWINF | byte 2 | invalid 250 |
| STEERINGWHEELHEATINDSTEP1 | byte 3 | invalid 250 |
| STEERINGWHEELHEATINDSTEP2 | byte 4 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "STEERINGWHEELHEATINGOPT"
16-23: "STEERINGWHEELHEATINGSWINF"
24-31: "STEERINGWHEELHEATINDSTEP1"
32-39: "STEERINGWHEELHEATINDSTEP2"
```

#### USM_Front_Seat_Heat_SET_M_RESP

cmd `0x28`, length ≥ 5 · 🟡 code

> stock USM\$ table FrontSeatHeat; the EV6 firmware answers its request (0x1128) in emulation with 5 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| FRONTSEATHEATDRVOPTION | byte 1 | invalid 250 |
| FRONTSEATHEATASTOPTION | byte 2 | invalid 250 |
| FRONTSEATHEATDRVSTATE | byte 3 | invalid 250 |
| FRONTSEATHEATASTSTATE | byte 4 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "FRONTSEATHEATDRVOPTION"
16-23: "FRONTSEATHEATASTOPTION"
24-31: "FRONTSEATHEATDRVSTATE"
32-39: "FRONTSEATHEATASTSTATE"
```

#### USM_All_Seat_Moving_SET_M_RESP

cmd `0x29`, length ≥ 14 · 🟡 code

> stock USM\$ table AllSeatMoving; the EV6 firmware answers its request (0x1129) in emulation with 14 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| ALLSEATMOVING_PSMOPTION | byte 1 | invalid 250 |
| ALLSEATMOVING_SEATPOSITIONMEMORY | byte 2 | invalid 250 |
| ALLSEATMOVING_PSMWARNING | byte 3 | invalid 250 |
| ALLSEATMOVING_PSMSEATPOSITION | byte 4 | invalid 250 |
| ALLSEATMOVING_SEATPOSPLYBCK | byte 5 | invalid 250 |
| ALLSEATMOVING_PSMSEATPOSSLDLMT | byte 6 | invalid 250 |
| ALLSEATMOVING_PSMSEATPOSRCLNLMT | byte 7 | invalid 250 |
| ALLSEATMOVING_APSMSEATPOSSLDLMT | byte 8 | invalid 250 |
| ALLSEATMOVING_APSMSEATPOSRCLNLMT | byte 9 | invalid 250 |
| ALLSEATMOVING_RRPSMSEATPOSSLDLMT | byte 10 | invalid 250 |
| ALLSEATMOVING_RLPSMSEATPOSSLDLMT | byte 11 | invalid 250 |
| ALLSEATMOVING_RLPSMSEATPOSSTA | byte 12 | invalid 250 |
| ALLSEATMOVING_RLPSM_ENABLE_STA | byte 13 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "ALLSEATMOVING_PSMOPTION"
16-23: "ALLSEATMOVING_SEATPOSITIONMEMORY"
24-31: "ALLSEATMOVING_PSMWARNING"
32-39: "ALLSEATMOVING_PSMSEATPOSITION"
40-47: "ALLSEATMOVING_SEATPOSPLYBCK"
48-55: "ALLSEATMOVING_PSMSEATPOSSLDLMT"
56-63: "ALLSEATMOVING_PSMSEATPOSRCLNLMT"
64-71: "ALLSEATMOVING_APSMSEATPOSSLDLMT"
72-79: "ALLSEATMOVING_APSMSEATPOSRCLNLMT"
80-87: "ALLSEATMOVING_RRPSMSEATPOSSLDLMT"
88-95: "ALLSEATMOVING_RLPSMSEATPOSSLDLMT"
96-103: "ALLSEATMOVING_RLPSMSEATPOSSTA"
104-111: "ALLSEATMOVING_RLPSM_ENABLE_STA"
```

#### USM_CMS_SET_M_RESP

cmd `0x2a`, length ≥ 8 · 🟡 code

> stock USM\$ table CameraMonitorSystem; the EV6 firmware answers its request (0x112a) in emulation with 8 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| AUTOREVERSE | byte 1 | invalid 250 |
| VISIONMIRRORLANECHANGEASSISTANT | byte 2 | invalid 250 |
| USERHEOSTATLEVEL | byte 3 | invalid 250 |
| DAYBRIGHTLEVELLHSTATUS | byte 4 | invalid 250 |
| NIGHTBRIGHTLEVELLHSTATUS | byte 5 | invalid 250 |
| DAYBRIGHTLEVELRHSTATUS | byte 6 | invalid 250 |
| NIGHTBRIGHTLEVELRHSTATUS | byte 7 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "AUTOREVERSE"
16-23: "VISIONMIRRORLANECHANGEASSISTANT"
24-31: "USERHEOSTATLEVEL"
32-39: "DAYBRIGHTLEVELLHSTATUS"
40-47: "NIGHTBRIGHTLEVELLHSTATUS"
48-55: "DAYBRIGHTLEVELRHSTATUS"
56-63: "NIGHTBRIGHTLEVELRHSTATUS"
```

#### USM_Convenience_SET_ETC_ADD_M_RESP

cmd `0x2b`, length ≥ 5 · 🟡 code

> stock USM\$ table ConvenienceEtcAdd; the EV6 firmware answers its request (0x112b) in emulation with 5 bytes

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| Item | byte 0 |  |  |
| REAROCCUPANTALERTNEW | byte 1 | setting_off_on | invalid 250 |
| REAROCCUPANTALERTNEWSENSOR | byte 2 |  | invalid 250 |
| CABINVENTILATIONALERT | byte 3 |  | invalid 250 |
| PASSENGERAIRBAG | byte 4 |  | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "REAROCCUPANTALERTNEW"
16-23: "REAROCCUPANTALERTNEWSENSOR"
24-31: "CABINVENTILATIONALERT"
32-39: "PASSENGERAIRBAG"
```

#### USM_Clu_Right_Gauge_M_RESP

cmd `0x2c`, length ≥ 14 · 🟡 code

> stock USM\$ table ClusterRightGauge; the EV6 firmware answers its request (0x112c) in emulation with 14 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| COMFORT | byte 1 | invalid 250 |
| NORMAL | byte 2 | invalid 250 |
| ECO | byte 3 | invalid 250 |
| SPORT | byte 4 | invalid 250 |
| SPORTPLUS | byte 5 | invalid 250 |
| SMART | byte 6 | invalid 250 |
| CUSTOM | byte 7 | invalid 250 |
| AUTOTERRAIN | byte 8 | invalid 250 |
| SNOW | byte 9 | invalid 250 |
| MUD | byte 10 | invalid 250 |
| SAND | byte 11 | invalid 250 |
| COMFORTREAR | byte 12 | invalid 250 |
| MYDRIVEMODE | byte 13 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "COMFORT"
16-23: "NORMAL"
24-31: "ECO"
32-39: "SPORT"
40-47: "SPORTPLUS"
48-55: "SMART"
56-63: "CUSTOM"
64-71: "AUTOTERRAIN"
72-79: "SNOW"
80-87: "MUD"
88-95: "SAND"
96-103: "COMFORTREAR"
104-111: "MYDRIVEMODE"
```

#### USM_Body_Type_M_RESP

cmd `0x2d`, length ≥ 2 · 🟡 code

> stock USM\$ table BodyType; the EV6 firmware answers its request (0x112d) in emulation with 2 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| BodyTypeOption | byte 1 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "BodyTypeOption"
```

#### USM_ERGO_M_RESP

cmd `0x2e`, length ≥ 9 · 🟡 code

> stock USM\$ table Ergo; the EV6 firmware answers its request (0x112e) in emulation with 9 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| COMFORTABLESTRETCH | byte 1 | invalid 250 |
| COMFORTABLESTRETCHTIME | byte 2 | invalid 250 |
| ALERTNESSASSIST | byte 3 | invalid 250 |
| ALERTNESSASSISTTIME | byte 4 | invalid 250 |
| POSTUREASSIST | byte 5 | invalid 250 |
| SMARTSUPPORT | byte 6 | invalid 250 |
| ACTIVEDIS | byte 7 | invalid 250 |
| SEATAIRSUPPORTINGSPORTMODE | byte 8 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "COMFORTABLESTRETCH"
16-23: "COMFORTABLESTRETCHTIME"
24-31: "ALERTNESSASSIST"
32-39: "ALERTNESSASSISTTIME"
40-47: "POSTUREASSIST"
48-55: "SMARTSUPPORT"
56-63: "ACTIVEDIS"
64-71: "SEATAIRSUPPORTINGSPORTMODE"
```

#### USM_Seat_2nd_Reg_L_M_RESP

cmd `0x2f`, length ≥ 10 · 🟡 code

> stock USM\$ table SEATBACKRECLINE_RLPSU; the EV6 firmware answers its request (0x112f) in emulation with 10 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| RLSLIDPOS | byte 1 | invalid 250 |
| RLRCLPOS | byte 2 | invalid 250 |
| RLTILTPOS | byte 3 | invalid 250 |
| RLLEGEXTPOS | byte 4 | invalid 250 |
| RLLEGSUPPOS | byte 5 | invalid 250 |
| RLHRESTSLIDPOS | byte 6 | invalid 250 |
| RLHRESTHEIGHTPOS | byte 7 | invalid 250 |
| REARMODESTATE | byte 8 | invalid 250 |
| FAILSTATE_POPUP | byte 9 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "RLSLIDPOS"
16-23: "RLRCLPOS"
24-31: "RLTILTPOS"
32-39: "RLLEGEXTPOS"
40-47: "RLLEGSUPPOS"
48-55: "RLHRESTSLIDPOS"
56-63: "RLHRESTHEIGHTPOS"
64-71: "REARMODESTATE"
72-79: "FAILSTATE_POPUP"
```

#### USM_Seat_2nd_Reg_R_M_RESP

cmd `0x30`, length ≥ 10 · 🟡 code

> stock USM\$ table SEATBACKRECLINE_RRPSU; the EV6 firmware answers its request (0x1130) in emulation with 10 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| RLSLIDPOS | byte 1 | invalid 250 |
| RLRCLPOS | byte 2 | invalid 250 |
| RLTILTPOS | byte 3 | invalid 250 |
| RLLEGEXTPOS | byte 4 | invalid 250 |
| RLLEGSUPPOS | byte 5 | invalid 250 |
| RLHRESTSLIDPOS | byte 6 | invalid 250 |
| RLHRESTHEIGHTPOS | byte 7 | invalid 250 |
| REARMODESTATE | byte 8 | invalid 250 |
| FAILSTATE_POPUP | byte 9 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "RLSLIDPOS"
16-23: "RLRCLPOS"
24-31: "RLTILTPOS"
32-39: "RLLEGEXTPOS"
40-47: "RLLEGSUPPOS"
48-55: "RLHRESTSLIDPOS"
56-63: "RLHRESTHEIGHTPOS"
64-71: "REARMODESTATE"
72-79: "FAILSTATE_POPUP"
```

#### USM_Eco_Vehicle_ETC_M_RESP

cmd `0x31`, length ≥ 3 · 🟡 code

> stock USM\$ table EcoVehicleETC; the EV6 firmware answers its request (0x1131) in emulation with 3 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| DECELERATION | byte 1 | invalid 250 |
| LINKTONAVIGATIONROUTE | byte 2 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "DECELERATION"
16-23: "LINKTONAVIGATIONROUTE"
```

#### USM_TOWMODE_M_RESP

cmd `0x33`, length ≥ 2 · 🟡 code

> stock USM\$ table TOWMODE; the EV6 firmware answers its request (0x1133) in emulation with 2 bytes

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| TOWWEIGHT | byte 1 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "TOWWEIGHT"
```

#### USM_Convenience_SET_Ventilated_M_RESP

cmd `0x0e`, length ≥ 10 · 🟡 code

> stock USM\$ table ConvenienceVentilate; the EV6 firmware answers its request (0x110e) in emulation with 10 bytes; ids 2 and 3 only, not 1..N, and the reply is longer than max id + 1

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| SEATWARMER | byte 2 | invalid 250 |
| DRIVERSTEERINGWHEEL | byte 3 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "?"
16-23: "SEATWARMER"
24-31: "DRIVERSTEERINGWHEEL"
```

#### USM_Driver_Assi_SET_ETC_M_RESP (with item 17)

cmd `0x26`, length ≥ 18 · 🟡 code

> stock USMService.onEvent (0x9126) reads item n at byte n through 17; a firmware that sends the 18th byte carries BLINDSPOTSAFETYWARNINGSOUND

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| SMARTCRUISECONTROL | byte 1 | invalid 250 |
| SMARTCRUISECONTROL_ACCELERATION | byte 2 | invalid 250 |
| SMARTCRUISECONTROL_DISTANCE | byte 3 | invalid 250 |
| SMARTCRUISECONTROL_REACTIONSPEED | byte 4 | invalid 250 |
| FORWARDCROSSTRAFFICSAFETY | byte 6 | invalid 250 |
| HIGHWAYLANECHANGEASSIST | byte 7 | invalid 250 |
| DRIVINGSAFETYAUTOOFFINNDRIVEMODE | byte 8 | invalid 250 |
| PARKINGSAFETYONOFF | byte 9 | invalid 250 |
| AUTONMODSTA | byte 10 | invalid 250 |
| FORWARDSIDESAFETY | byte 11 | invalid 250 |
| SCC_ML_OnOffEquipSta | byte 12 | invalid 250 |
| SCC_Char1Sta | byte 13 | invalid 250 |
| SCC_Char2Sta | byte 14 | invalid 250 |
| SCC_Char3Sta | byte 15 | invalid 250 |
| LANESAFETYTYPENEW2_LDW | byte 16 | invalid 250 |
| BLINDSPOTSAFETYWARNINGSOUND | byte 17 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "SMARTCRUISECONTROL"
16-23: "SMARTCRUISECONTROL_ACCELERATION"
24-31: "SMARTCRUISECONTROL_DISTANCE"
32-39: "SMARTCRUISECONTROL_REACTIONSPEED"
40-47: "?"
48-55: "FORWARDCROSSTRAFFICSAFETY"
56-63: "HIGHWAYLANECHANGEASSIST"
64-71: "DRIVINGSAFETYAUTOOFFINNDRIVEMODE"
72-79: "PARKINGSAFETYONOFF"
80-87: "AUTONMODSTA"
88-95: "FORWARDSIDESAFETY"
96-103: "SCC_ML_OnOffEquipSta"
104-111: "SCC_Char1Sta"
112-119: "SCC_Char2Sta"
120-127: "SCC_Char3Sta"
128-135: "LANESAFETYTYPENEW2_LDW"
136-143: "BLINDSPOTSAFETYWARNINGSOUND"
```

#### USM_Driver_Assi_SET_ETC_M_RESP

cmd `0x26`, length ≥ 17 · 🟡 code

> stock USM\$ table DriverAssistETC; the EV6 firmware answers its request (0x1126) in emulation with 17 bytes; ids 1-4 and 6-17 (no 5); this firmware stops at byte 16, so id 17 BLINDSPOTSAFETYWARNINGSOUND is only in the 18-byte form above

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| SMARTCRUISECONTROL | byte 1 | invalid 250 |
| SMARTCRUISECONTROL_ACCELERATION | byte 2 | invalid 250 |
| SMARTCRUISECONTROL_DISTANCE | byte 3 | invalid 250 |
| SMARTCRUISECONTROL_REACTIONSPEED | byte 4 | invalid 250 |
| FORWARDCROSSTRAFFICSAFETY | byte 6 | invalid 250 |
| HIGHWAYLANECHANGEASSIST | byte 7 | invalid 250 |
| DRIVINGSAFETYAUTOOFFINNDRIVEMODE | byte 8 | invalid 250 |
| PARKINGSAFETYONOFF | byte 9 | invalid 250 |
| AUTONMODSTA | byte 10 | invalid 250 |
| FORWARDSIDESAFETY | byte 11 | invalid 250 |
| SCC_ML_OnOffEquipSta | byte 12 | invalid 250 |
| SCC_Char1Sta | byte 13 | invalid 250 |
| SCC_Char2Sta | byte 14 | invalid 250 |
| SCC_Char3Sta | byte 15 | invalid 250 |
| LANESAFETYTYPENEW2_LDW | byte 16 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "SMARTCRUISECONTROL"
16-23: "SMARTCRUISECONTROL_ACCELERATION"
24-31: "SMARTCRUISECONTROL_DISTANCE"
32-39: "SMARTCRUISECONTROL_REACTIONSPEED"
40-47: "?"
48-55: "FORWARDCROSSTRAFFICSAFETY"
56-63: "HIGHWAYLANECHANGEASSIST"
64-71: "DRIVINGSAFETYAUTOOFFINNDRIVEMODE"
72-79: "PARKINGSAFETYONOFF"
80-87: "AUTONMODSTA"
88-95: "FORWARDSIDESAFETY"
96-103: "SCC_ML_OnOffEquipSta"
104-111: "SCC_Char1Sta"
112-119: "SCC_Char2Sta"
120-127: "SCC_Char3Sta"
128-135: "LANESAFETYTYPENEW2_LDW"
```

#### USM_DIGITALKEY_2nd_M_RESP

cmd `0x34`, length ≥ 10 · 🟡 code

> stock USM\$ table DigitalKeyInfo2; the EV6 firmware answers its request (0x1134) in emulation with 10 bytes; item 6 NFCCARD1_SERIAL is a string, probably bytes 6-9, unread

| Field | At | Notes |
| --- | --- | --- |
| Item | byte 0 |  |
| DIGITALKEYINFO2OPT | byte 1 | invalid 250 |
| SHAREDPHNREGSTAT | byte 2 | invalid 250 |
| DIGITALKEYPROFILERVAL | byte 3 | invalid 250 |
| CARDKEYENBLRVAL | byte 4 | invalid 250 |
| VALETDIGITALKEY | byte 5 | invalid 250 |

```mermaid
packet-beta
0-7: "Item"
8-15: "DIGITALKEYINFO2OPT"
16-23: "SHAREDPHNREGSTAT"
24-31: "DIGITALKEYPROFILERVAL"
32-39: "CARDKEYENBLRVAL"
40-47: "VALETDIGITALKEY"
```

#### USM_Dual_Light_SET_LAMP_M_RESP

cmd `0x35`, length ≥ 10 · 🟡 code

> stock USMService.onEvent (0x9135): no item byte, three big-endian u16 colours then four bytes, the same layout whether byte 0 is 0xfa or not; the set (0x1135) is 9 bytes, type then three u16 with 0x0200 meaning unchanged, type 0xfa all; the EV6 firmware answers request 0x1135 in emulation with 10 bytes, the colours 0x0200 (unchanged)

| Field | At | Type |
| --- | --- | --- |
| MLMBOTTOMRED | byte 0 | u16 |
| MLMBOTTOMGREEN | byte 2 | u16 |
| MLMBOTTOMBLUE | byte 4 | u16 |
| MLMSPEEDN | byte 6 |  |
| MLMCOLORN | byte 7 |  |
| MLMMODE | byte 8 |  |
| MLMRECOMMEND | byte 9 |  |

```mermaid
packet-beta
0-15: "MLMBOTTOMRED"
16-31: "MLMBOTTOMGREEN"
32-47: "MLMBOTTOMBLUE"
48-55: "MLMSPEEDN"
56-63: "MLMCOLORN"
64-71: "MLMMODE"
72-79: "MLMRECOMMEND"
```

#### USM_HUD_SET_ON_OFF_M_RESP

cmd `0x01`, length ≥ 3 · 🟡 code

> no stock table; the EV6 firmware answers its request (0x1101) in emulation with 3 bytes

| Field | At |
| --- | --- |
| Byte0 | byte 0 |

```mermaid
packet-beta
0-7: "Byte0"
```

#### USM_Driver_Assi_SET_SCC_M_RESP

cmd `0x05`, length ≥ 1 · 🟡 code

> no stock table; the EV6 firmware answers its request (0x1105) in emulation with 1 bytes; 0xfa when unset

| Field | At |
| --- | --- |
| Item | byte 0 |

```mermaid
packet-beta
0-7: "Item"
```

#### USM_Cluster_SET_ENG_Reset_M_RESP

cmd `0x0b`, length ≥ 2 · 🟡 code

> no stock table; the EV6 firmware answers its request (0x110b) in emulation with 2 bytes

| Field | At |
| --- | --- |
| Byte0 | byte 0 |

```mermaid
packet-beta
0-7: "Byte0"
```

#### USM_Reset_USM_SETTING_M_RESP

cmd `0x10`, length ≥ 1 · 🟡 code

> no stock table; the EV6 firmware answers its request (0x1110) in emulation with 1 bytes

| Field | At |
| --- | --- |
| Byte0 | byte 0 |

```mermaid
packet-beta
0-7: "Byte0"
```

#### USM_UserProfile_ALL_NFC_0_M_RESP

cmd `0x13`, length ≥ 14 · 🟡 code

> stock USMService.onEvent, byte-to-field pairing from the odex iput-quick field offsets, resolved against USMService's field layout; bytes 4-9 are the NFC BD address as hex; the EV6 firmware answers request 0x1113 in emulation with 14 bytes; stock name is USM_UserProfile_ALL_NFC_0_M_REQ although it is micom to SoC

| Field | At | Type | Notes |
| --- | --- | --- | --- |
| PhonePairingRValue | byte 0 |  | invalid 250 |
| IMSPairingErr | byte 1 |  | invalid 250 |
| NFC_BD_Addr_exist_result | byte 2 |  | invalid 250 |
| NFC_Support_result | byte 3 |  | invalid 250 |
| NFC_BD_Address_result | byte 4 | str |  |
| NFCCard1RValue | byte 10 |  | invalid 250 |
| NFCCard2RValue | byte 11 |  | invalid 250 |
| Owner_PhoneRValue | byte 12 |  | invalid 250 |
| DigitalKeyEnableRValue | byte 13 |  | invalid 250 |

```mermaid
packet-beta
0-7: "PhonePairingRValue"
8-15: "IMSPairingErr"
16-23: "NFC_BD_Addr_exist_result"
24-31: "NFC_Support_result"
32-79: "NFC_BD_Address_result"
80-87: "NFCCard1RValue"
88-95: "NFCCard2RValue"
96-103: "Owner_PhoneRValue"
104-111: "DigitalKeyEnableRValue"
```

#### USM_UserProfile_ALL_NFC_1_M_RESP

cmd `0x14`, length ≥ 10 · 🟡 code

> stock USMService.onEvent, byte-to-field pairing from the odex iput-quick field offsets, resolved against USMService's field layout; bytes 2-7 (strUserProfile_PhoneNumberOnWPC) are a number the SoC formats as hex (%06X of bytes 2-4, %X of bytes 5-7, each little-endian), shown as two halves; the EV6 firmware answers request 0x1114 in emulation with 10 bytes; stock name is USM_UserProfile_ALL_NFC_1_M_REQ although it is micom to SoC

| Field | At | Type | Notes |
| --- | --- | --- | --- |
| IMSRValue | byte 0 |  | invalid 250 |
| IDRValue | byte 1 |  | invalid 250 |
| PhoneNumberOnWPC low | byte 2 | str little |  |
| PhoneNumberOnWPC high | byte 5 | str little |  |
| DigitalKeyExit | byte 8 |  | invalid 250 |
| DigitalKeyGuide | byte 9 |  | invalid 250 |

```mermaid
packet-beta
0-7: "IMSRValue"
8-15: "IDRValue"
16-39: "PhoneNumberOnWPC low"
40-63: "PhoneNumberOnWPC high"
64-71: "DigitalKeyExit"
72-79: "DigitalKeyGuide"
```

#### USM_DigitalKey_Info_M_RESP

cmd `0x1e`, length ≥ 14 · 🟡 code

> stock USMService.onEvent: Item 1-6 (or 0xfa for all) says which of Manufacturer (byte 1), VendorCode (bytes 2-4), Serial (bytes 5-8), Year, Month, Date the reply carries, each big-endian at its own offset; the string fields are the stock hex of those bytes; the field per offset is from the odex iput-quick offsets resolved against USMService's field layout (VendorCode precedes Serial); the EV6 firmware answers request 0x111e in emulation with 14 bytes

| Field | At | Type |
| --- | --- | --- |
| Item | byte 0 |  |
| Manufacturer | byte 1 |  |
| VendorCode | byte 2 | str |
| Serial | byte 5 | str |
| Year | byte 9 | u16 |
| Month | byte 11 |  |
| Date | byte 12 | u16 |

```mermaid
packet-beta
0-7: "Item"
8-15: "Manufacturer"
16-39: "VendorCode"
40-71: "Serial"
72-87: "Year"
88-95: "Month"
96-111: "Date"
```

#### USM_UserProfile_Rx_NFC_2_M_RESP

cmd `0x1f`, length ≥ 8 · 🟡 code

> stock USMService.onEvent: all 8 bytes are UserProfile PhoneNumber, little-endian, which the SoC formats as hex (%08X of bytes 0-3, then %X of bytes 4-7), shown as two halves; the stock's %X drops leading zeros, these halves keep them; the EV6 firmware answers request 0x111f in emulation with 8 bytes

| Field | At | Type |
| --- | --- | --- |
| PhoneNumber low | byte 0 | str little |
| PhoneNumber high | byte 4 | str little |

```mermaid
packet-beta
0-31: "PhoneNumber low"
32-63: "PhoneNumber high"
```

### 43 c2 00 c3



#### DATC_Clu_OutTempC

cmd `0x01`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 1 (func 0xc301); the EV6 firmware sends it in emulation when CAN 0x226 byte 3 bits 0..7 changes; other builds: DE_22_E CAN 0x1DF byte 0 bits 0..7; TM_PE_H CAN 0x1DF byte 0 bits 0..7; MQ4_22_P CAN 0x1DF byte 0 bits 0..7; SK3_22_E CAN 0x1DF byte 0 bits 0..7

| Field | At |
| --- | --- |
| DATC_Clu_OutTempC | byte 0 |

```mermaid
packet-beta
0-7: "DATC_Clu_OutTempC"
```

#### DATC_AutoDefogBlink

cmd `0x14`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 20 (func 0xc314); the DE_22_E firmware sends it in emulation when CAN 0x132 byte 5 bits 0..1 changes; same source in TM_PE_H, SK3_22_E

| Field | At |
| --- | --- |
| DATC_AutoDefogBlink | byte 0 |

```mermaid
packet-beta
0-7: "DATC_AutoDefogBlink"
```

#### DATC_AirCleaningSystemStatus

cmd `0x1a`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 26 (func 0xc31a); the MQ4_22_P firmware sends it in emulation when CAN 0x32D byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| DATC_AirCleaningSystemStatus | byte 0 |

```mermaid
packet-beta
0-7: "DATC_AirCleaningSystemStatus"
```

#### DATC_SelfDiagDisp

cmd `0x21`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 33 (func 0xc321); the EV6 firmware sends it in emulation when CAN 0x384 byte 5 bits 0..7 changes; other builds: DE_22_E CAN 0x133 byte 1 bits 0..7; TM_PE_H CAN 0x133 byte 1 bits 0..7; SK3_22_E CAN 0x133 byte 1 bits 0..7

| Field | At |
| --- | --- |
| DATC_SelfDiagDisp | byte 0 |

```mermaid
packet-beta
0-7: "DATC_SelfDiagDisp"
```

#### DATC_DiagMode

cmd `0x22`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 34 (func 0xc322); the DE_22_E firmware sends it in emulation when CAN 0x133 byte 0 bits 0..1 changes; same source in TM_PE_H, SK3_22_E

| Field | At |
| --- | --- |
| DATC_DiagMode | byte 0 |

```mermaid
packet-beta
0-7: "DATC_DiagMode"
```

#### DATC_Variant

cmd `0x26`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 38 (func 0xc326); the DE_22_E firmware sends it in emulation when CAN 0x133 byte 7 bits 0..7 changes; same source in TM_PE_H, SK3_22_E

| Field | At |
| --- | --- |
| DATC_Variant | byte 0 |

```mermaid
packet-beta
0-7: "DATC_Variant"
```

#### CF_DATC_Option1

cmd `0x30`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 48 (func 0xc330); the DE_22_E firmware sends it in emulation when CAN 0x135 byte 4 bits 0..7 changes; same source in TM_PE_H, SK3_22_E

| Field | At |
| --- | --- |
| CF_DATC_Option1 | byte 0 |

```mermaid
packet-beta
0-7: "CF_DATC_Option1"
```

#### CF_DATC_Option3

cmd `0x39`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 57 (func 0xc339); the DE_22_E firmware sends it in emulation when CAN 0x135 byte 6 bits 0..7 changes; same source in TM_PE_H

| Field | At |
| --- | --- |
| CF_DATC_Option3 | byte 0 |

```mermaid
packet-beta
0-7: "CF_DATC_Option3"
```

#### CF_Datc_DefLogic_USM_State

cmd `0x3b`, length 1 · 🟢 captured

> stock UNIDatcProtocol TE_RX_IL ordinal 59 (func 0xc33b); the EV6 firmware sends it in emulation when CAN 0x427 byte 5 bits 0..1 changes; other builds: DE_22_E CAN 0x134 byte 0 bits 0..1; micom-tap on an EV6 (2026-12-08): the micom's answer to each climate-defog-defrost write, echoing its value

| Field | At | Enum |
| --- | --- | --- |
| CF_Datc_DefLogic_USM_State | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "CF_Datc_DefLogic_USM_State"
```

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Drive mode data

cmd `0x40`, length ≥ 16 · 🟡 code

> stock SystemService SYS_DRIVE_MODE_DATA_M_RESP 0x8140 -> NModeHandler.updateDriveModeData: Device on status and Fault status are 16 flags each, the first in the top bit; feedback 0-15 one nibble each, high nibble first; byte 16 RevIndication and 17 DriveMode2Type when sent. No value names in the stock code

| Field | At | Type |
| --- | --- | --- |
| ASD mode | byte 0 |  |
| Valid | byte 1 |  |
| Current drive mode | byte 2 |  |
| Drive mode type | byte 3 |  |
| Device on status | byte 4 | u16 |
| Individual mode feedback 0 | byte 6 bits 7:4 |  |
| Individual mode feedback 1 | byte 6 bits 3:0 |  |
| Individual mode feedback 2 | byte 7 bits 7:4 |  |
| Individual mode feedback 3 | byte 7 bits 3:0 |  |
| Individual mode feedback 4 | byte 8 bits 7:4 |  |
| Individual mode feedback 5 | byte 8 bits 3:0 |  |
| Individual mode feedback 6 | byte 9 bits 7:4 |  |
| Individual mode feedback 7 | byte 9 bits 3:0 |  |
| Individual mode feedback 8 | byte 10 bits 7:4 |  |
| Individual mode feedback 9 | byte 10 bits 3:0 |  |
| Individual mode feedback 10 | byte 11 bits 7:4 |  |
| Individual mode feedback 11 | byte 11 bits 3:0 |  |
| Individual mode feedback 12 | byte 12 bits 7:4 |  |
| Individual mode feedback 13 | byte 12 bits 3:0 |  |
| Individual mode feedback 14 | byte 13 bits 7:4 |  |
| Individual mode feedback 15 | byte 13 bits 3:0 |  |
| Fault status | byte 14 | u16 |

#### DATC seat and wheel heat status

cmd `0x55`, length ≥ 1 · 🟡 code

> stock SystemService SYS_DATC_SEAT_WHEEL_TEMP_STATUS_M_RESP 0x8155 -> onDATCSeatWheelTempStatusChanged; VehicleSetting keeps it as persist.sys.seatWheelHeat

| Field | At |
| --- | --- |
| Status | byte 0 |

```mermaid
packet-beta
0-7: "Status"
```

#### Rheostat step

cmd `0x79`, length ≥ 1 · 🟡 code

> stock SystemService SYS_RHEOSTAT_STEP_INFO_M 0x8179 -> broadcast RHEOSTAT_STEP_CHANGED (extra RHEOSTAT_STEP)

| Field | At |
| --- | --- |
| Step | byte 0 |

```mermaid
packet-beta
0-7: "Step"
```

#### Additional drive mode status

cmd `0x81`, length ≥ 1 · 🟡 code

> stock SystemService SYS_ADD_DRIVE_MODE_STATUS_M_RESP 0x8181 -> broadcast ADDITIONAL_DRIVEMODE_STATUS; VehicleSetting reads byte 0 only, as BrakePedalModeValue

| Field | At |
| --- | --- |
| Brake pedal mode | byte 0 |

```mermaid
packet-beta
0-7: "Brake pedal mode"
```

#### MKBD illumination

cmd `0x85`, length ≥ 1 · 🟡 code

> stock SystemService SYS_MKBD_ILLUMISTATE 0x8185 -> broadcast com.mobis.action.MKBD_ILLUMISTATE

| Field | At |
| --- | --- |
| State | byte 0 |

```mermaid
packet-beta
0-7: "State"
```

### 0c 88 ?? 8c



#### Status flag

cmd `0x02`, length 3 · 🟡 code

> HEVService status-flag setter; seen live as 57 00 NN

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Climate power draw | byte 1 | u16 | W |

```mermaid
packet-beta
0-7: "?"
8-23: "Climate power draw"
```

#### Range, climate

cmd `0x02`, length 4 · 🟢 captured

> HEVService flag ADDED_DIST_DATC_OFF (0x26); seen live as 2a 00 f3 08 beside cluster Range=243 km

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Range, climate on | byte 1 | u16 | km |
| Range added, climate off | byte 3 |  | km |

```mermaid
packet-beta
0-7: "?"
8-23: "Range, climate on"
24-31: "Range added, climate off"
```

#### Range, climate (0x25)

cmd `0x02`, length 4 · 🟢 captured

> HEVService flag ADDED_DIST_DATC_OFF (0x26); seen live as 25 01 6b 07

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Range, climate on | byte 1 | u16 | km |
| Range added, climate off | byte 3 |  | km |

```mermaid
packet-beta
0-7: "?"
8-23: "Range, climate on"
24-31: "Range added, climate off"
```

#### Charge time to full

cmd `0x02`, length 3 · 🟢 captured

> HEVService item 0x14 REAL_SC_REM_TIME (HEVFlag CHARGING_INTEGRATED_REM_TIME): the time left while charging; seen live falling 1 a minute to 0 at the end; on the EV6 at 7.2 kW, sent on change in 10-minute steps (640, 630, 620), so no re-request is needed while charging

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Charge time to full | byte 1 | u16 | min |

```mermaid
packet-beta
0-7: "?"
8-23: "Charge time to full"
```

#### Charge time estimate, DC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x0e QC_REM_TIME: a DC fast charge's time to full, while not charging; 10-41 seen

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Charge time estimate, DC | byte 1 | u16 | min |

```mermaid
packet-beta
0-7: "?"
8-23: "Charge time estimate, DC"
```

#### Charge time estimate, AC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x13 SC_REM_TIME_EVSE_PHEV, an EV's NOT_CHAR_EVSE_REM_TIME (CAN DB generation > 0): a wallbox's time to full, while not charging; 20-220 seen, rising as the charge fell

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Charge time estimate, AC | byte 1 | u16 | min |

```mermaid
packet-beta
0-7: "?"
8-23: "Charge time estimate, AC"
```

#### Charge time estimate, DC custom

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x61 VCRM_QCHCHRGRMNTIMEVALCUSTOM: DC time to full at the custom charge power

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Charge time estimate, DC custom | byte 1 | u16 | min |

```mermaid
packet-beta
0-7: "?"
8-23: "Charge time estimate, DC custom"
```

#### Charge limit, AC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x21 SOC_SC_CHG (TARGET_SOC_SLOW): x0.5 % from the set side's pct / 0.5; never seen

| Field | At | Scale | Unit |
| --- | --- | --- | --- |
| Charge limit, AC | byte 2 | 0.5 | % |

```mermaid
packet-beta
0-15: "?"
16-23: "Charge limit, AC"
```

#### Charge limit, DC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x22 SOC_QC_CHG (TARGET_SOC_QUICK): x0.5 % from the set side's pct / 0.5; never seen

| Field | At | Scale | Unit |
| --- | --- | --- | --- |
| Charge limit, DC | byte 2 | 0.5 | % |

```mermaid
packet-beta
0-15: "?"
16-23: "Charge limit, DC"
```

#### Battery conditioning mode

cmd `0x02`, length 3 · 🟢 captured

> HEVService item 0x63 EV_BATTERYCONDITIONING (HEVFlag 0x5e); EV6 2026-12-09: 2 after the EV setting was enabled

| Field | At | Enum |
| --- | --- | --- |
| Battery conditioning mode | byte 2 | batt_cond_mode |

```mermaid
packet-beta
0-15: "?"
16-23: "Battery conditioning mode"
```

#### Battery conditioning failure

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x79 BMS_BATTCONDFAILPOPUP (HEVFlag 0x73); never seen

| Field | At | Enum |
| --- | --- | --- |
| Battery conditioning failure | byte 2 | batt_cond_failure |

```mermaid
packet-beta
0-15: "?"
16-23: "Battery conditioning failure"
```

#### VCU ready

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x2c VCU_RDY (HEVFlag 45); never seen; stock under QEMU with micom-fake: the range appears once it is 1

| Field | At | Type |
| --- | --- | --- |
| VCU ready | byte 2 | bool |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU ready"
```

#### Winter mode

cmd `0x02`, length 3 · 🟢 captured

> HEVService item 0x44 XEV_WINTERMODESTA; EV6 2026-12-09: 1 right after the battery conditioning setting was enabled

| Field | At |
| --- | --- |
| Winter mode | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "Winter mode"
```

#### AC charging current

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x51 OBC_CHGINCURRMODSTA, getInCurrModeValue(v, true); never seen

| Field | At | Enum |
| --- | --- | --- |
| AC charging current | byte 2 | ac_current |

```mermaid
packet-beta
0-15: "?"
16-23: "AC charging current"
```

#### V2L discharge limit

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x50 CHRG_V2XDISCHRGLIMSOCVAL_SYNC; never seen

| Field | At |
| --- | --- |
| V2L discharge limit | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "V2L discharge limit"
```

#### Range at charge limit, AC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x1f SOC_DTE_SC_CHG (DTE_SLOW_CHARGER_SOC); 406-414 seen

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Range at charge limit, AC | byte 1 | u16 | km |

```mermaid
packet-beta
0-7: "?"
8-23: "Range at charge limit, AC"
```

#### Range at charge limit, DC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x20 SOC_DTE_QC_CHG (DTE_QUICK_CHARGER_SOC)

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Range at charge limit, DC | byte 1 | u16 | km |

```mermaid
packet-beta
0-7: "?"
8-23: "Range at charge limit, DC"
```

#### Trip energy

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x5e XEV_BATPWRSUM_KWH: the battery energy used; x0.1 kWh is a fit (20 -> 360 while the pack's energy fell 33 kWh), medium confidence

| Field | At | Type | Scale | Unit |
| --- | --- | --- | --- | --- |
| Trip energy | byte 1 | u16 | 0.1 | kWh |

```mermaid
packet-beta
0-7: "?"
8-23: "Trip energy"
```

#### Average efficiency

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x06 CLU_AVGFCL (AVG_FCI): 0-0x3ff; x0.1, per kWh in the unit item 0x05 gives (km or mi), is a guess, medium confidence; 31-41 seen

| Field | At | Type | Scale |
| --- | --- | --- | --- |
| Average efficiency | byte 1 | u16 | 0.1 |

```mermaid
packet-beta
0-7: "?"
8-23: "Average efficiency"
```

#### HEV status (full)

cmd `0x01`, length ≥ 183 · 🟡 code

> HEVService DATA_M_RESP as below, and [0x8d] into EV_BATTERYCONDITIONING (len >= 0x8e), [0xb6] into BMS_BATTCONDFAILPOPUP

| Field | At | Type | Scale | Unit | Enum |
| --- | --- | --- | --- | --- | --- |
| Range, climate on | byte 60 | u16 |  | km |  |
| Range added, climate off | byte 54 |  |  | km |  |
| Average efficiency | byte 9 | u16 | 0.1 |  |  |
| Charge time estimate, DC | byte 19 | u16 |  | min |  |
| Charge time estimate, AC | byte 29 | u16 |  | min |  |
| Charge time to full | byte 31 | u16 |  | min |  |
| Range at charge limit, AC | byte 46 | u16 |  | km |  |
| Range at charge limit, DC | byte 48 | u16 |  | km |  |
| Charge limit, AC | byte 50 |  | 0.5 | % |  |
| Charge limit, DC | byte 51 |  | 0.5 | % |  |
| Battery conditioning mode | byte 141 |  |  |  | batt_cond_mode |
| Battery conditioning failure | byte 182 |  |  |  | batt_cond_failure |

#### HEV status

cmd `0x01`, length ≥ 130 · 🟢 captured

> HEVService DATA_M_RESP (hkmc-gen5w-ev); byte 129 from six 182-byte replies, 2026-11-11/12, one while charging

| Field | At | Type | Scale | Unit |
| --- | --- | --- | --- | --- |
| Range, climate on | byte 60 | u16 |  | km |
| Range added, climate off | byte 54 |  |  | km |
| Average efficiency | byte 9 | u16 | 0.1 |  |
| Charge time estimate, DC | byte 19 | u16 |  | min |
| Charge time estimate, AC | byte 29 | u16 |  | min |
| Charge time to full | byte 31 | u16 |  | min |
| Range at charge limit, AC | byte 46 | u16 |  | km |
| Range at charge limit, DC | byte 48 | u16 |  | km |
| Charge limit, AC | byte 50 |  | 0.5 | % |
| Charge limit, DC | byte 51 |  | 0.5 | % |
| Charging power | byte 129 |  | 0.1 | kW |

#### EV power block

cmd `0x5c`, length ≥ 29 · 🟡 code

> HEVService setHEVStatusValue calls

| Field | At | Type | Unit | Notes |
| --- | --- | --- | --- | --- |
| Other ECUs | byte 0 |  |  | invalid 255 |
| AVN motor power | byte 1 | u16 |  | invalid 65535 |
| E-compressor | byte 3 | u16 |  | invalid 65535 |
| PTC heater | byte 8 | u16 |  | invalid 65535 |
| Climate total | byte 10 | u16 | W | invalid 65535 |
| Battery heater | byte 12 |  | W | invalid 255 |
| Battery heater total | byte 13 |  | Wh | invalid 255 |
| MG1 power | byte 14 | u16 | kW | invalid 65535 |
| MG2 power | byte 16 | u16 | kW | invalid 65535 |
| MG1 energy | byte 18 | u16 | Wh | invalid 65535 |
| MG2 energy | byte 20 | u16 | Wh | invalid 65535 |
| LDC load | byte 22 |  |  | invalid 255 |
| Climate power | byte 23 | u16 | W | invalid 65535 |
| Battery compressor | byte 25 | u16 | W | invalid 65535 |
| Battery energy | byte 27 | u16 | Wh | invalid 65535 |

```mermaid
packet-beta
0-7: "Other ECUs"
8-23: "AVN motor power"
24-39: "E-compressor"
40-63: "?"
64-79: "PTC heater"
80-95: "Climate total"
96-103: "Battery heater"
104-111: "Battery heater total"
112-127: "MG1 power"
128-143: "MG2 power"
144-159: "MG1 energy"
160-175: "MG2 energy"
176-183: "LDC load"
184-199: "Climate power"
200-215: "Battery compressor"
216-231: "Battery energy"
```

#### Departure timers

cmd `0x55`, length ≥ 8 · 🟡 code

> HEVService G3CAN_VCU_04_1_M (func 0x8c55, gen > 0); 0 in all 43k frames of a 2026-11 capture (nothing set)

| Field | At |
| --- | --- |
| Departure 1 hour | byte 3 bits 4:0 |
| Departure 1 minute bits | byte 3 bits 7:5 |
| Departure 2 hour | byte 4 bits 4:0 |
| Departure 2 minute bits | byte 4 bits 7:5 |
| Departure 1 Monday | byte 5 bits 1:0 |
| Departure 1 Tuesday | byte 5 bits 3:2 |
| Departure 1 Wednesday | byte 5 bits 5:4 |
| Departure 1 Thursday | byte 5 bits 7:6 |
| Departure 1 enabled | byte 6 bits 1:0 |
| Departure 1 Friday | byte 6 bits 3:2 |
| Departure 1 Saturday | byte 6 bits 5:4 |
| Departure 1 Sunday | byte 6 bits 7:6 |
| Departure 2 Monday | byte 7 bits 1:0 |
| Departure 2 Tuesday | byte 7 bits 3:2 |
| Departure 2 Wednesday | byte 7 bits 5:4 |
| Departure 2 Thursday | byte 7 bits 7:6 |

#### Charger state

cmd `0x4f`, length ≥ 4 · 🟢 captured

> HEVService OBC ready (CAN DB generation >= 2); boot record byte 120 = 02; 0x8c4f byte 3 01 unplugged in every 2026-11 capture, 51 for the whole of an AC charge on 2026-11-12 (12 8e 51 51 00 00 00 00 live)

| Field | At |
| --- | --- |
| Charger ready | byte 3 bits 1:0 |
| On-board charger charging | byte 3 bits 6:6 |

#### CR_CLU_TOTALDTEDISP

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x02 CR_CLU_TOTALDTEDISP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 4 bits 0..7; CAN 0x226 byte 5 bits 0..3 changes

| Field | At | Type |
| --- | --- | --- |
| CR_CLU_TOTALDTEDISP | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "CR_CLU_TOTALDTEDISP"
```

#### CLU_TRIPUNIT

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x03 CLU_TRIPUNIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 5 bits 4..5 changes

| Field | At |
| --- | --- |
| CLU_TRIPUNIT | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CLU_TRIPUNIT"
```

#### CLU_AVGFCU

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x05 CLU_AVGFCU (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x226 byte 7 bits 0..1 changes

| Field | At |
| --- | --- |
| CLU_AVGFCU | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CLU_AVGFCU"
```

#### CLU_TERMAVGSYNC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x07 CLU_TERMAVGSYNC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 4 bits 6..7 changes

| Field | At |
| --- | --- |
| CLU_TERMAVGSYNC | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CLU_TERMAVGSYNC"
```

#### CLU_TERMAVGFCI

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x08 CLU_TERMAVGFCI (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 5 bits 2..7; CAN 0x2FF byte 6 bits 2..3 changes

| Field | At | Type |
| --- | --- | --- |
| CLU_TERMAVGFCI | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "CLU_TERMAVGFCI"
```

#### MM_CR_CLU_SOC_SEG

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x0c MM_CR_CLU_SOC_SEG (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x474 byte 7 bits 1..5 changes

| Field | At |
| --- | --- |
| MM_CR_CLU_SOC_SEG | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "MM_CR_CLU_SOC_SEG"
```

#### DATC_EV_SCNDISP

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x0d DATC_EV_SCNDISP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x384 byte 4 bits 2..2 changes

| Field | At |
| --- | --- |
| DATC_EV_SCNDISP | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "DATC_EV_SCNDISP"
```

#### SC_REM_TIME_120V

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x0f SC_REM_TIME_120V (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x1F7 byte 2 bits 0..7; CAN 0x1F7 byte 3 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| SC_REM_TIME_120V | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "SC_REM_TIME_120V"
```

#### AVG_FCL_DR_INFO_RESET

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x15 AVG_FCL_DR_INFO_RESET (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| AVG_FCL_DR_INFO_RESET | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "AVG_FCL_DR_INFO_RESET"
```

#### AVG_FCL_DR_INFO

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x16 AVG_FCL_DR_INFO (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 4..7; CAN 0x2FF byte 4 bits 4..5 changes

| Field | At | Type |
| --- | --- | --- |
| AVG_FCL_DR_INFO | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "AVG_FCL_DR_INFO"
```

#### DISPLAY_SOC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x18 DISPLAY_SOC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FC byte 7 bits 0..7 changes

| Field | At |
| --- | --- |
| DISPLAY_SOC | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "DISPLAY_SOC"
```

#### STD_CHA_120V

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x1a STD_CHA_120V (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x326 byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| STD_CHA_120V | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "STD_CHA_120V"
```

#### CHG_STS

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x1c CHG_STS (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x326 byte 4 bits 0..1 changes

| Field | At |
| --- | --- |
| CHG_STS | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CHG_STS"
```

#### BMS_FST_CHA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x27 BMS_FST_CHA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 0 bits 4..5 changes

| Field | At |
| --- | --- |
| BMS_FST_CHA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "BMS_FST_CHA"
```

#### FST_EVSE_FIT_ALARM

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x28 FST_EVSE_FIT_ALARM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 0 bits 2..3 changes

| Field | At |
| --- | --- |
| FST_EVSE_FIT_ALARM | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "FST_EVSE_FIT_ALARM"
```

#### EV_RDY

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x2b EV_RDY (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x36 byte 3 bits 4..5 changes

| Field | At |
| --- | --- |
| EV_RDY | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "EV_RDY"
```

#### AVG_FCI_DIGIT

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x2e AVG_FCI_DIGIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 5 bits 0..1 changes

| Field | At |
| --- | --- |
| AVG_FCI_DIGIT | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "AVG_FCI_DIGIT"
```

#### DRIVE_INFO_DIGIT

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x2f DRIVE_INFO_DIGIT (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2FF byte 3 bits 2..3 changes

| Field | At |
| --- | --- |
| DRIVE_INFO_DIGIT | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "DRIVE_INFO_DIGIT"
```

#### ENERGYMAP_1000MS

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x30 ENERGYMAP_1000MS (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x25C byte 4 bits 0..7; CAN 0x25C byte 5 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| ENERGYMAP_1000MS | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "ENERGYMAP_1000MS"
```

#### BMS_EVENERGYCAPA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x34 BMS_EVENERGYCAPA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x331 byte 6 bits 0..7; CAN 0x331 byte 7 bits 0..7 changes; 2 Wh a step per projection.ev-routing (github.com/xwtk/projection.ev-routing, from Open-HMG's: 38700 on a 2022 Ioniq 5 USA = 77.4 kWh; it reads HEVFlag 0x35), and the full HEV status frame (item 0x01) in our tests carries 0x972c = 38700 at an offset we do not decode, which fits an EV6 pack of 77.4 kWh

| Field | At | Type | Scale | Unit |
| --- | --- | --- | --- | --- |
| BMS_EVENERGYCAPA | byte 1 | u16 | 2 | Wh |

```mermaid
packet-beta
0-7: "?"
8-23: "BMS_EVENERGYCAPA"
```

#### CF_LDC_12VCharge

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x3a CF_LDC_12VCharge (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x256 byte 3 bits 4..5 changes

| Field | At |
| --- | --- |
| CF_LDC_12VCharge | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CF_LDC_12VCharge"
```

#### VCMS_RDY

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x3b VCMS_RDY (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30B byte 4 bits 2..3 changes

| Field | At |
| --- | --- |
| VCMS_RDY | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_RDY"
```

#### VCMS_CHGSTOPALARM

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x3c VCMS_CHGSTOPALARM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30B byte 7 bits 6..7 changes

| Field | At |
| --- | --- |
| VCMS_CHGSTOPALARM | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_CHGSTOPALARM"
```

#### VCMS_CHGINCURRMODSTA

cmd `0x02`, length 3 · 🟢 captured

> HEVService item 0x3d VCMS_CHGINCURRMODSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 4 bits 0..1 changes; EV6 2026-12-09: the code just written with 0x5e, 01, 02 or 03

| Field | At |
| --- | --- |
| VCMS_CHGINCURRMODSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_CHGINCURRMODSTA"
```

#### VCMS_CHGALARM_STA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x3e VCMS_CHGALARM_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30D byte 7 bits 0..3 changes

| Field | At |
| --- | --- |
| VCMS_CHGALARM_STA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_CHGALARM_STA"
```

#### VCMS_CHGALARM_SUBCODE

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x3f VCMS_CHGALARM_SUBCODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30D byte 7 bits 4..7 changes

| Field | At |
| --- | --- |
| VCMS_CHGALARM_SUBCODE | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_CHGALARM_SUBCODE"
```

#### OBC_SYSRDY_STA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x40 OBC_SYSRDY_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2E6 byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| OBC_SYSRDY_STA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "OBC_SYSRDY_STA"
```

#### VCU_AVNDTEONCALCSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x41 VCU_AVNDTEONCALCSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B7 byte 1 bits 3..4 changes

| Field | At |
| --- | --- |
| VCU_AVNDTEONCALCSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_AVNDTEONCALCSTA"
```

#### VCU_DTEOFFDISPSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x42 VCU_DTEOFFDISPSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B6 byte 4 bits 0..1 changes

| Field | At |
| --- | --- |
| VCU_DTEOFFDISPSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_DTEOFFDISPSTA"
```

#### VCU_LOWSOCALERTSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x43 VCU_LOWSOCALERTSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B6 byte 4 bits 2..4 changes

| Field | At |
| --- | --- |
| VCU_LOWSOCALERTSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_LOWSOCALERTSTA"
```

#### VCMS_V2LMODE

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x4e VCMS_V2LMODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 4 bits 5..7 changes

| Field | At |
| --- | --- |
| VCMS_V2LMODE | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_V2LMODE"
```

#### VCMS_V2GMODE

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x4f VCMS_V2GMODE (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 4 bits 2..4 changes

| Field | At |
| --- | --- |
| VCMS_V2GMODE | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_V2GMODE"
```

#### VCU_DTENAVIROUTEVAL

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x53 VCU_DTENAVIROUTEVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2B7 byte 2 bits 0..7; CAN 0x2B7 byte 3 bits 0..1 changes

| Field | At | Type |
| --- | --- | --- |
| VCU_DTENAVIROUTEVAL | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "VCU_DTENAVIROUTEVAL"
```

#### VCU_FATCPWRUSEVAL

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x54 VCU_FATCPWRUSEVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x37 byte 0 bits 0..7 changes

| Field | At |
| --- | --- |
| VCU_FATCPWRUSEVAL | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_FATCPWRUSEVAL"
```

#### VCMS_CHRGINLETTYP

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x56 VCMS_CHRGINLETTYP (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x30E byte 3 bits 0..7 changes

| Field | At |
| --- | --- |
| VCMS_CHRGINLETTYP | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCMS_CHRGINLETTYP"
```

#### VCU_UTILMODUSMSTA

cmd `0x02`, length 3 · 🟢 captured

> HEVService item 0x58 VCU_UTILMODUSMSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2AE byte 4 bits 0..1 changes; EV6 2026-12-09: 2 (on) 0.8 s after the utility mode was enabled

| Field | At | Enum |
| --- | --- | --- |
| VCU_UTILMODUSMSTA | byte 2 | utility_mode |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_UTILMODUSMSTA"
```

#### VCU_UTILMODWRNMSGSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x59 VCU_UTILMODWRNMSGSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2AE byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| VCU_UTILMODWRNMSGSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_UTILMODWRNMSGSTA"
```

#### MCU_MG1INVTCTRLRDYSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x5c MCU_MG1INVTCTRLRDYSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x10B byte 7 bits 0..1 changes

| Field | At |
| --- | --- |
| MCU_MG1INVTCTRLRDYSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "MCU_MG1INVTCTRLRDYSTA"
```

#### MCU_MG2INVTRDYSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x5d MCU_MG2INVTRDYSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x121 byte 7 bits 0..1 changes

| Field | At |
| --- | --- |
| MCU_MG2INVTRDYSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "MCU_MG2INVTRDYSTA"
```

#### MCU_MG1GENPOWER_WH

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x5f MCU_MG1GENPOWER_WH (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x397 byte 4 bits 0..7; CAN 0x397 byte 5 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| MCU_MG1GENPOWER_WH | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "MCU_MG1GENPOWER_WH"
```

#### MCU_MG2GENPOWER_WH

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x60 MCU_MG2GENPOWER_WH (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2EC byte 4 bits 0..7; CAN 0x2EC byte 5 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| MCU_MG2GENPOWER_WH | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "MCU_MG2GENPOWER_WH"
```

#### VCU_MXPWR_MDSTA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x68 VCU_MXPWR_MDSTA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 0..1 changes

| Field | At |
| --- | --- |
| VCU_MXPWR_MDSTA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_MXPWR_MDSTA"
```

#### VCU_MXPWR_MDSEGVAL

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x69 VCU_MXPWR_MDSEGVAL (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 2..6 changes

| Field | At |
| --- | --- |
| VCU_MXPWR_MDSEGVAL | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_MXPWR_MDSEGVAL"
```

#### VCU_MXPWR_MDOSD

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x6a VCU_MXPWR_MDOSD (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x2C2 byte 6 bits 7..7 changes

| Field | At |
| --- | --- |
| VCU_MXPWR_MDOSD | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_MXPWR_MDOSD"
```

#### VCRM_QCKCHRGPWR_CUSTOM

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x6b VCRM_QCKCHRGPWR_CUSTOM (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x1F9 byte 4 bits 2..7 changes

| Field | At |
| --- | --- |
| VCRM_QCKCHRGPWR_CUSTOM | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCRM_QCKCHRGPWR_CUSTOM"
```

#### MCU_MG1MOTMXPWR_SPEC

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x6c MCU_MG1MOTMXPWR_SPEC (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x253 byte 6 bits 2..7 changes

| Field | At |
| --- | --- |
| MCU_MG1MOTMXPWR_SPEC | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "MCU_MG1MOTMXPWR_SPEC"
```

#### BMS_HV_BATT_AUTO_DCH_OP_STA

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x74 BMS_HV_BATT_AUTO_DCH_OP_STA (HEV\$SignalID); the EV6 firmware sends it in emulation when CAN 0x237 byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| BMS_HV_BATT_AUTO_DCH_OP_STA | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "BMS_HV_BATT_AUTO_DCH_OP_STA"
```

#### ODOMETER

cmd `0x02`, length 4 · 🟡 code

> HEVService item 0x1e ODOMETER (HEV\$SignalID): id, then a 24-bit value; the EV6 firmware sends it in emulation when CAN 0x227 byte 1 bits 0..7; CAN 0x227 byte 2 bits 0..7; CAN 0x227 byte 3 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| ODOMETER | byte 1 | u24 little |

```mermaid
packet-beta
0-7: "?"
8-31: "ODOMETER"
```

#### CCM_CERT_PCID1

cmd `0x02`, length 4 · 🟡 code

> HEVService item 0x64 CCM_CERT_PCID1 (HEV\$SignalID): id, then a 24-bit value; the EV6 firmware sends it in emulation when CAN 0x357 byte 5 bits 0..7; CAN 0x357 byte 6 bits 0..7; CAN 0x357 byte 7 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| CCM_CERT_PCID1 | byte 1 | u24 little |

```mermaid
packet-beta
0-7: "?"
8-31: "CCM_CERT_PCID1"
```

#### CLU_EVDTEDISP

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x00 CLU_EVDTEDISP (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x1D1 byte 0 bits 0; CAN 0x1D1 byte 1 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| CLU_EVDTEDISP | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "CLU_EVDTEDISP"
```

#### HCU_MOTGENPWR

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x09 HCU_MOTGENPWR (HEV\$SignalID); the TM_PE_H V003.205 firmware sends it in emulation when CAN 0x163 byte 0 bits 0..5 changes

| Field | At |
| --- | --- |
| HCU_MOTGENPWR | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "HCU_MOTGENPWR"
```

#### SC_REM_TIME_ICCB_DOM

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x10 SC_REM_TIME_ICCB_DOM (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x1F8 byte 2 bits 0..7; CAN 0x1F8 byte 1 bits 0..7 changes; also seen in DE_22_E, MQ4_22_P, SK3_22_E

| Field | At | Type |
| --- | --- | --- |
| SC_REM_TIME_ICCB_DOM | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "SC_REM_TIME_ICCB_DOM"
```

#### SC_REM_TIME_ICCB_EURO

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x11 SC_REM_TIME_ICCB_EURO (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x1F8 byte 4 bits 0..7; CAN 0x1F8 byte 3 bits 0..7 changes; also seen in DE_22_E, MQ4_22_P, SK3_22_E

| Field | At | Type |
| --- | --- | --- |
| SC_REM_TIME_ICCB_EURO | byte 1 | u16 |

```mermaid
packet-beta
0-7: "?"
8-23: "SC_REM_TIME_ICCB_EURO"
```

#### SC_REM_TIME_EVSE_EV

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x12 SC_REM_TIME_EVSE_EV (HEV\$SignalID); the DE_22_E V002.205 firmware sends it in emulation when CAN 0x55E byte 6 bits 0..7; CAN 0x55E byte 7 bits 0..7 changes; also seen in SK3_22_E

| Field | At | Type |
| --- | --- | --- |
| SC_REM_TIME_EVSE_EV | byte 1 | u16 little |

```mermaid
packet-beta
0-7: "?"
8-23: "SC_REM_TIME_EVSE_EV"
```

#### HEV_RDY

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x19 HEV_RDY (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x5C8 byte 0 bits 0..1 changes

| Field | At |
| --- | --- |
| HEV_RDY | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "HEV_RDY"
```

#### TGSOC_GPSCHG

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x31 TGSOC_GPSCHG (HEV\$SignalID); the SK3_22_E V002.205 firmware sends it in emulation when CAN 0x55D byte 7 bits 0..7 changes

| Field | At |
| --- | --- |
| TGSOC_GPSCHG | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "TGSOC_GPSCHG"
```

#### CF_HCU_RDY

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x36 CF_HCU_RDY (HEV\$SignalID); the TM_PE_H V003.205 firmware sends it in emulation when CAN 0x550 byte 3 bits 0 changes

| Field | At |
| --- | --- |
| CF_HCU_RDY | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CF_HCU_RDY"
```

#### CR_SDC_TOTPWRGEN

cmd `0x02`, length 4 · 🟡 code

> HEVService item 0x38 CR_SDC_TOTPWRGEN (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x28C byte 6 bits 0..7; CAN 0x28C byte 5 bits 0..7; CAN 0x28C byte 4 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| CR_SDC_TOTPWRGEN | byte 1 | u24 |

```mermaid
packet-beta
0-7: "?"
8-31: "CR_SDC_TOTPWRGEN"
```

#### CF_SDC_INST

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x39 CF_SDC_INST (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x28C byte 3 bits 0..1 changes

| Field | At |
| --- | --- |
| CF_SDC_INST | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CF_SDC_INST"
```

#### OBC_CHRGINLETTYP

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x55 OBC_CHRGINLETTYP (HEV\$SignalID); the MQ4_22_P V002.205 firmware sends it in emulation when CAN 0x575 byte 7 bits 0..7 changes

| Field | At |
| --- | --- |
| OBC_CHRGINLETTYP | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "OBC_CHRGINLETTYP"
```

#### VCU_LOWSOCDISPPCVal

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x62 VCU_LOWSOCDISPPCVal (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x2B9 byte 0 bits 0..3 changes

| Field | At |
| --- | --- |
| VCU_LOWSOCDISPPCVal | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "VCU_LOWSOCDISPPCVal"
```

#### CCM_CERT_PCID2

cmd `0x02`, length 9 · 🟡 code

> HEVService item 0x65 CCM_CERT_PCID2 (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x358 byte 7 bits 0..7; CAN 0x358 byte 6 bits 0..7; CAN 0x358 byte 5 bits 0..7; CAN 0x358 byte 4 bits 0..7; CAN 0x358 byte 3 bits 0..7; CAN 0x358 byte 2 bits 0..7; CAN 0x358 byte 1 bits 0..7; CAN 0x358 byte 0 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| CCM_CERT_PCID2 | byte 1 | str little |

```mermaid
packet-beta
0-7: "?"
8-71: "CCM_CERT_PCID2"
```

#### CCM_CERT_PCID3

cmd `0x02`, length 8 · 🟡 code

> HEVService item 0x66 CCM_CERT_PCID3 (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x359 byte 6 bits 0..7; CAN 0x359 byte 5 bits 0..7; CAN 0x359 byte 4 bits 0..7; CAN 0x359 byte 3 bits 0..7; CAN 0x359 byte 2 bits 0..7; CAN 0x359 byte 1 bits 0..7; CAN 0x359 byte 0 bits 0..7 changes

| Field | At | Type |
| --- | --- | --- |
| CCM_CERT_PCID3 | byte 1 | str little |

```mermaid
packet-beta
0-7: "?"
8-63: "CCM_CERT_PCID3"
```

#### CCM_PCIDDISP_OPT

cmd `0x02`, length 3 · 🟡 code

> HEVService item 0x67 CCM_PCIDDISP_OPT (HEV\$SignalID); the NE1_E V001.208 (Ioniq 5) firmware sends it in emulation when CAN 0x359 byte 7 bits 0..1 changes

| Field | At |
| --- | --- |
| CCM_PCIDDISP_OPT | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "CCM_PCIDDISP_OPT"
```

### hev

`0c 88 01 8c`: logcat MicomD 2026-10-16

#### EV message timeout info

cmd `0x67`, length 1 · 🟡 code

> stock HEVService EV_MSG_TIMEOUT_INFO_M 0x8c67: 1 = HEVTimeOutStatus TIMEOUT_ON for items 0x19 (always), 0x40 (EV), 0xb and 0x9 (PHEV); via emulation: f0 while the source frames are missing

| Field | At |
| --- | --- |
| DISPLAY_SOC timeout | byte 0 bits 7 |
| VCU_DTEOFFDISPSTA timeout | byte 0 bits 6 |
| TOTAL_DTE timeout | byte 0 bits 5 |
| ELECTRIC_DTE timeout | byte 0 bits 4 |

### 0c 88 ?? 8c



#### Schedule settings

cmd `0x53`, length ≥ 8 · 🟡 code

> HEVService G3CAN_VCU_04_2_M (func 0x8c53); seen 8 times as 00 14 10 02 00 40 00 50 (20:00-16:00, mode 0, climate off)

| Field | At | Enum |
| --- | --- | --- |
| Departure 2 enabled | byte 0 bits 1:0 |  |
| Departure 2 Friday | byte 0 bits 3:2 |  |
| Departure 2 Saturday | byte 0 bits 5:4 |  |
| Departure 2 Sunday | byte 0 bits 7:6 |  |
| Off-peak start hour | byte 1 bits 4:0 |  |
| Off-peak start minute bits | byte 1 bits 7:5 |  |
| Off-peak end hour | byte 2 bits 4:0 |  |
| Off-peak end minute bits | byte 2 bits 7:5 |  |
| Scheduled charging mode | byte 5 bits 1:0 | sched_charge_mode |
| Scheduled climate | byte 7 bits 1:0 |  |
| Scheduled climate temperature | byte 7 bits 7:2 |  |

#### Scheduled charge window

cmd `0x54`, length ≥ 8 · 🟡 code

> HEVService G3CAN_VCU_04_3_M (func 0x8c54); seen 13 times as 00 01 00 40 ff ff ff 0f (no window)

| Field | At |
| --- | --- |
| Scheduled climate defrost | byte 0 bits 1:0 |
| Temperature unit | byte 3 bits 7:6 |
| Scheduled charge start day | byte 4 bits 2:0 |
| Scheduled charge start hour | byte 4 bits 7:3 |
| Scheduled charge start minute | byte 5 bits 5:0 |
| Scheduled charge end hour | byte 6 bits 5:1 |

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Power state

cmd `0x08`, length 3 · 🟡 code

> micom firmware FUN_0006ee40; firmware emulation, ACC off to state 0

| Field | At | Enum |
| --- | --- | --- |
| Power state | byte 1 | power_state |

```mermaid
packet-beta
0-7: "?"
8-15: "Power state"
```

#### Power state (ACC on)

cmd `0x08`, length 2 · 🟡 code

> firmware emulation: ff 01 8a 01 81 08 00 03 01 05 fb on ACC on

| Field | At | Enum |
| --- | --- | --- |
| Power state | byte 1 | power_state |

```mermaid
packet-beta
0-7: "?"
8-15: "Power state"
```

#### ACC edge

cmd `0x33`, length 1 · 🟡 code

> firmware emulation: 0x8133 [01] on ACC off, [02] on ACC on

| Field | At | Enum |
| --- | --- | --- |
| ACC | byte 0 | acc_edge |

```mermaid
packet-beta
0-7: "ACC"
```

#### IGN1

cmd `0x0a`, length 1 · 🟢 captured

> stock SYS_IGN_STATUS_M (0x810a); 00 at ACC off, 01 at ACC on, 2026-11 captures; micom firmware FUN_00062f9c

| Field | At | Type |
| --- | --- | --- |
| IGN1 | byte 0 | bool |

```mermaid
packet-beta
0-7: "IGN1"
```

#### Vehicle ready

cmd `0x0b`, length 1 · 🟡 code

> stock SYS_ALTERNATE_STATUS_M (0x810b, ALT-L); micom firmware, 0x810b sender (a CAN value, debounced 0.5 s)

| Field | At | Type |
| --- | --- | --- |
| Vehicle ready | byte 0 | bool |

```mermaid
packet-beta
0-7: "Vehicle ready"
```

#### Charge warning

cmd `0x0c`, length 1 · 🟡 code

> stock SYS_FUELWARNING_STATUS_M (0x810c); micom firmware FUN_00073e46

| Field | At | Type |
| --- | --- | --- |
| Charge warning | byte 0 | bool |

```mermaid
packet-beta
0-7: "Charge warning"
```

#### Illumination

cmd `0x0d`, length 1 · 🟡 code

> stock SystemService/VideoSetupService SYS_ILLUMINATION_STATUS_M; micom firmware 0x810d sender; firmware emulation

| Field | At | Enum |
| --- | --- | --- |
| Illumination | byte 0 | illumination |

```mermaid
packet-beta
0-7: "Illumination"
```

#### Boot record (full)

cmd `0x01`, length ≥ 149 · 🟡 code

> stock SystemService InitialCarInfo; 149 bytes, byte 120 = 02 and byte 7 = ca in 2026-11 captures

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| Boot mode | byte 0 |  | boot_mode |
| Reset reason | byte 1 |  | reset_reason |
| Driving regulation | byte 2 | bool |  |
| Illumination | byte 4 |  | illumination |
| ACC | byte 7 bits 7 | bool |  |
| IGN1 | byte 7 bits 6 | bool |  |
| Vehicle ready | byte 7 bits 5 | bool |  |
| IGN3 | byte 7 bits 1 | bool |  |
| Reverse | byte 8 bits 6 | bool |  |
| Parking brake | byte 8 bits 1 | bool |  |
| Dim mode | byte 18 |  | dim_mode |
| CAN DB generation | byte 120 |  |  |
| Light sensor fitted | byte 130 | bool |  |
| Driving regulation B | byte 148 | bool |  |

#### Regulation inputs

cmd `0x89`, length ≥ 3 · 🟢 captured

> stock SYS_SPEED_REG_TYPE_B_M_RESP (0x8189) -> onGearPStatus / onParkingBrakeStatus / onEPBStatus; 3 frames, 2026-11

| Field | At | Type |
| --- | --- | --- |
| In P | byte 0 | bool |
| Parking brake lever | byte 1 | bool |
| EPB state | byte 2 |  |

```mermaid
packet-beta
0-7: "In P"
8-15: "Parking brake lever"
16-23: "EPB state"
```

#### Boot record

cmd `0x01`, length ≥ 19 · 🟢 captured

> stock SystemService requestBootMode / InitialCarInfo; micom firmware 0x0101 handler (0x7767a: byte 4 at 0x77884, dim mode config 0xb7 at 0x77986); captured 2026-11-08 in reply to boot-mode-request

| Field | At | Enum |
| --- | --- | --- |
| Boot mode | byte 0 | boot_mode |
| Reset reason | byte 1 | reset_reason |
| Illumination | byte 4 | illumination |
| Dim mode | byte 18 | dim_mode |

```mermaid
packet-beta
0-7: "Boot mode"
8-15: "Reset reason"
16-31: "?"
32-39: "Illumination"
40-143: "?"
144-151: "Dim mode"
```

#### Rheostat level

cmd `0x45`, length ≥ 1 · 🟡 code

> stock SYS_RHEOSTAT_M (func 0x8145)

| Field | At |
| --- | --- |
| Rheostat level | byte 0 |

```mermaid
packet-beta
0-7: "Rheostat level"
```

#### System 0x819B

cmd `0x9b`, length ≥ 8 · 🟡 code

> stock battSoc, func 0x819b byte 7

| Field | At | Unit |
| --- | --- | --- |
| 12 V battery charge | byte 7 | % |

```mermaid
packet-beta
0-55: "?"
56-63: "12 V battery charge"
```

### camera

`01 c4 01 81`

#### Rear view guide lines

cmd `0x7e`, length 1 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: the micom's answer to each rear-view-guide-lines write, echoing its value

| Field | At | Enum |
| --- | --- | --- |
| State | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "State"
```

### status_rx

`4d c3 00 cd`: micom-tap strace on an EV6, 2026-12-08: the brightness button

#### Brightness button

cmd `0x03`, length 1 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: 3 presses of up and 2 of down, each followed by a 0

| Field | At | Enum |
| --- | --- | --- |
| Button | byte 0 | brightness_button |

```mermaid
packet-beta
0-7: "Button"
```

### system_rx

`01 8a 01 81`: the CPU-alive request

#### SVM mode

cmd `0xfb`, length 1 · 🟠 inferred

> stock HKMC_EngineerMode camera.SVM\$d.onEvent: data[0] == 2 selects 97.5 MHz, anything else 111.8; the reply to svm-mode-request

| Field | At | Enum |
| --- | --- | --- |
| Mode | byte 0 | svm_mode |

```mermaid
packet-beta
0-7: "Mode"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### 12 V battery

cmd `0x14`, length ≥ 1 · 🟡 code

> stock BODY Batt_SoC

| Field | At | Unit |
| --- | --- | --- |
| 12 V battery charge (body) | byte 0 | % |

```mermaid
packet-beta
0-7: "12 V battery charge (body)"
```

### display_rx

`08 8c 01 88`: EV6 micom firmware V002.208, firmware emulation

#### Display 0x880C

cmd `0x0c`, length ≥ 1 · 🟡 code

> firmware emulation: 0x080C [00] answered ff 08 8c 01 88 0c 00 02 02 fe

| Field | At |
| --- | --- |
| Display 0x880C | byte 0 |

```mermaid
packet-beta
0-7: "Display 0x880C"
```

#### Rheostat

cmd `0x10`, length ≥ 1 · 🟡 code

> firmware emulation: 0x0810 [00] answered 14

| Field | At |
| --- | --- |
| Rheostat step | byte 0 |

```mermaid
packet-beta
0-7: "Rheostat step"
```

#### Display 0x8813

cmd `0x13`, length ≥ 1 · 🟡 code

> firmware emulation: 0x0813 [00] answered 32

| Field | At |
| --- | --- |
| Display 0x8813 | byte 0 |

```mermaid
packet-beta
0-7: "Display 0x8813"
```

#### Current brightness

cmd `0x1b`, length ≥ 2 · 🟡 code

> stock current brightness request 0x081B and its reply; micom firmware 0x081B handler

| Field | At | Type |
| --- | --- | --- |
| Current brightness | byte 0 | u16 |

```mermaid
packet-beta
0-15: "Current brightness"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### Vehicle speed

cmd `0x20`, length ≥ 2 · 🟢 captured

> drive 2026-11, micomd snapshots against Car Scanner OBD2 speed (r >= 0.99)

| Field | At | Scale | Unit |
| --- | --- | --- | --- |
| Vehicle speed | byte 1 | 0.804672 | km/h |
| Vehicle speed (mph) | byte 1 | 0.5 | mph |

### cluster_rx

`0d 8f 01 8d`: battery and cruise; cluster_tx's reverse

#### Battery

cmd `0x47`, length ≥ 7 · 🟢 captured

> drive 2026-11, micomd snapshots against Car Scanner OBD2 displayed SoC, minimum battery temperature (r 0.998), remaining energy (r >= 0.99) and battery inlet temperature (fit 0.53*raw-44)

| Field | At | Type | Scale | Offset | Unit |
| --- | --- | --- | --- | --- | --- |
| State of charge | byte 0 |  | 0.5 |  | % |
| Battery minimum temperature | byte 1 | i8 |  |  | °C |
| Battery remaining energy | byte 2 | u16 | 0.002 |  | kWh |
| Battery inlet temperature | byte 6 |  | 0.5 | -40 | °C |

```mermaid
packet-beta
0-7: "State of charge"
8-15: "Battery minimum temperature"
16-31: "Battery remaining energy"
32-47: "?"
48-55: "Battery inlet temperature"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### Battery conditioning

cmd `0x53`, length 1 · 🟢 captured

> micom-precondition test 2026-11-09 00:16-00:18, parked READY, pack 18 °C

| Field | At | Type |
| --- | --- | --- |
| Battery conditioning | byte 0 | bool |

```mermaid
packet-beta
0-7: "Battery conditioning"
```

### cluster_rx

`0d 8f 01 8d`: battery and cruise; cluster_tx's reverse

#### Cruise control

cmd `0x46`, length ≥ 1 · 🟢 captured

> drive 2026-11, labelled cruise off/resume/off/set toggles

| Field | At | Enum |
| --- | --- | --- |
| Cruise control | byte 0 | cruise |

```mermaid
packet-beta
0-7: "Cruise control"
```

#### Range

cmd `0x43`, length ≥ 5 · 🟢 captured

> 02 00 75 00 bc against the cluster's 117 mi

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Range | byte 3 | u16 | km |
| Range (mi) | byte 1 | u16 | mi |

```mermaid
packet-beta
0-7: "?"
8-23: "Range (mi)"
24-39: "Range"
```

#### Speed limit

cmd `0x2d`, length ≥ 15 · 🟢 captured

> drive 2026-11, 41k frames: 50-75 mph in 5s, every one 2 * mph - 10 at byte 4

| Field | At | Unit |
| --- | --- | --- |
| Speed limit | byte 14 | mph |

```mermaid
packet-beta
0-111: "?"
112-119: "Speed limit"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### Odometer

cmd `0x22`, length ≥ 3 · 🟢 captured

> 06 c4 0c (44340.4 km) against the cluster's 27551 mi

| Field | At | Scale | Unit |
| --- | --- | --- | --- |
| Odometer | bit 7, 24 long | 0.1 | km |

### climate_panel

`43 c2 00 c3`

#### Outdoor temperature

cmd `0x02`, length ≥ 1 · 🟢 captured

> 5e against the cluster's 54 F

| Field | At | Scale | Offset | Unit | Notes |
| --- | --- | --- | --- | --- | --- |
| Outdoor temperature | byte 0 | 0.5555555555555556 | -40 | C | invalid 255 |
| Outdoor temperature (F) | byte 0 |  | -40 | F | invalid 255 |

### tuner_rx

`03 87 01 83`: micom-tap strace on an EV6, 2026-12-08: the echo of every tuner_tx frame

#### Radio sub tuner frequency

cmd `0x2f`, length 2 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: it echoes each radio-sub-tune frequency (224 of 224), so 9970 is 99.7 MHz

| Field | At | Type | Scale | Unit |
| --- | --- | --- | --- | --- |
| Radio sub tuner frequency | byte 0 | u16 | 0.01 | MHz |

```mermaid
packet-beta
0-15: "Radio sub tuner frequency"
```

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Vehicle speed (whole km/h)

cmd `0x31`, length 2 · 🟢 captured

> drive 2026-11-08 18:21-18:36 against Car Scanner OBD2 [HVAC] Real Vehicle Speed, and against ground speed from the phone's positions (579 10 s windows above 40 km/h) and the unit's gpsd

| Field | At | Type | Unit |
| --- | --- | --- | --- |
| Vehicle speed (whole km/h) | byte 0 | u16 | km/h |

```mermaid
packet-beta
0-15: "Vehicle speed (whole km/h)"
```

### diag_relay

`40 c7 80 c0`: stock HscanMicomService (rcvId 0xc7); seen only in logs taken while Car Scanner polled over OBD. Its requests (c7 40 80 40 cmd 0xad, UDS 22 01 02-05 and 0a-0c) also go out every 5 minutes from the SoC with no tester attached (EV6 logs 2026-12-08, 22:28-00:15), most likely from the stock hscand, which HscanMicomService starts and which sends through HscanMicomService.sendPacket; not confirmed which process

#### OBD pack remaining (PID 0x5b)

cmd `0xad`, length 3 · 🟢 captured

> drive 2026-11-08 against Car Scanner OBD2 [BMS] State of Charge BMS (r 0.997, change 0.83): fit 0.383*raw+2.1; payloads 41 5b xx

| Field | At | Scale | Unit |
| --- | --- | --- | --- |
| OBD pack remaining | byte 2 | 0.39215686274509803 | % |

```mermaid
packet-beta
0-15: "?"
16-23: "OBD pack remaining"
```

### 0c 88 ?? 8c



#### Charging power

cmd `0x02`, length 3 · 🟢 captured

> AC charge 2026-11-12: 5b 00 48 against the pack's remaining energy (+1.51 kWh in 16 min) and a 30 A wallbox

| Field | At | Type | Scale | Unit |
| --- | --- | --- | --- | --- |
| Charging power | byte 1 | u16 | 0.1 | kW |

```mermaid
packet-beta
0-7: "?"
8-23: "Charging power"
```

#### Charging cable

cmd `0x02`, length 3 · 🟢 captured

> AC charge 2026-11-12: 1b 00 01 at plug-in; with it, not decoded: 0x3e (02 at plug-in, then 0d; 08 once charging), 0x3f, 0x1c, 0x3a (01 by the time it charged)

| Field | At |
| --- | --- |
| Charging cable connected | byte 2 |

```mermaid
packet-beta
0-15: "?"
16-23: "Charging cable connected"
```

### climate_panel

`43 c2 00 c3`

#### Climate snapshot

cmd `0x00`, length ≥ 59 · 🟢 captured

> stock DATCService All_Datc_Resp; the reply to climate-status-request on an EV6 (2026-12-09), 90 bytes, byte 1 0x5d with the dash at 53 F; micom-livi splits it the same way

| Field | At |
| --- | --- |
| Snapshot climate on (OpSts) | byte 15 |
| Snapshot driver set point (C raw) | byte 2 |
| Snapshot fan (raw) | byte 18 |

```mermaid
packet-beta
0-15: "?"
16-23: "Snapshot driver set point (C raw)"
24-119: "?"
120-127: "Snapshot climate on (OpSts)"
128-143: "?"
144-151: "Snapshot fan (raw)"
```

### tele_rx

`0b 8e 01 8b`: stock BCMService 0x8bc3/0x8bc7; 0x8bc3 seen unasked

#### B-CAN validity

cmd `0xc7`, length ≥ 3 · 🟡 code

> stock BCMService BCAN_VALID (0x8bc7)

| Field | At | Type |
| --- | --- | --- |
| B-CAN valid | byte 1 | bool |
| MM-CAN | byte 2 | bool |

```mermaid
packet-beta
0-7: "?"
8-15: "B-CAN valid"
16-23: "MM-CAN"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### Body snapshot

cmd `0x0c`, length ≥ 37 · 🟡 code

> stock BCMService ALL_BCM_Resp (0xc40c); never captured

| Field | At | Unit |
| --- | --- | --- |
| Snapshot driver door open | byte 3 |  |
| Snapshot driver door lock | byte 2 |  |
| Snapshot 12 V charge | byte 19 | % |

```mermaid
packet-beta
0-15: "?"
16-23: "Snapshot driver door lock"
24-31: "Snapshot driver door open"
32-151: "?"
152-159: "Snapshot 12 V charge"
```

### usm_rx

`11 92 01 91`: stock USMService; deltas seen at IGN on

#### Units (USM)

cmd `0x11`, length ≥ 8 · 🟡 code

> stock USMService Unit_SET (0x9111)

| Field | At | Enum |
| --- | --- | --- |
| Distance unit code | byte 1 | distance_unit_code |
| Temperature unit code | byte 2 | temperature_unit_code |
| Efficiency unit code (km) | byte 3 |  |
| Efficiency unit code (mi) | byte 4 |  |
| Tire pressure unit code | byte 5 |  |

```mermaid
packet-beta
0-7: "?"
8-15: "Distance unit code"
16-23: "Temperature unit code"
24-31: "Efficiency unit code (km)"
32-39: "Efficiency unit code (mi)"
40-47: "Tire pressure unit code"
```

#### Units (USM) distance delta

cmd `0x11`, length ≥ 8 · 🟢 captured

> sent distance_speed_unit 1 and 2 from micom-tap on an EV6 (2026-12-08): each was answered by a delta with the value as the code

| Field | At | Enum |
| --- | --- | --- |
| Distance unit code | byte 1 | distance_unit_code |

```mermaid
packet-beta
0-7: "?"
8-15: "Distance unit code"
```

#### Units (USM) temperature delta

cmd `0x11`, length ≥ 8 · 🟢 captured

> sent temperature_unit 1 and 2 from micom-tap on an EV6 (2026-12-08): the delta's code was 0 for Celsius and 1 for Fahrenheit

| Field | At | Enum |
| --- | --- | --- |
| Temperature unit code | byte 2 | temperature_unit_code |

```mermaid
packet-beta
0-15: "?"
16-23: "Temperature unit code"
```

### climate_panel

`43 c2 00 c3`

#### DATC_TempUnit

cmd `0x0e`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 14 (func 0xc30e); the EV6 firmware sends it in emulation when CAN 0x382 byte 5 bits 0..1 changes

| Field | At |
| --- | --- |
| DATC_TempUnit | byte 0 |

```mermaid
packet-beta
0-7: "DATC_TempUnit"
```

#### CF_DATC_Option2

cmd `0x31`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 49 (func 0xc331); the EV6 firmware sends it in emulation when CAN 0x3B2 byte 6 bits 0..3 changes

| Field | At |
| --- | --- |
| CF_DATC_Option2 | byte 0 |

```mermaid
packet-beta
0-7: "CF_DATC_Option2"
```

#### Auto defog

cmd `0x2c`, length 1 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: the micom's answer to each climate-auto-defog write, with its value inverted (0 written, 1 answered); read as the menu's state after the last write, which left the setting on

| Field | At | Enum |
| --- | --- | --- |
| State | byte 0 | off_on_bit_inverted |

```mermaid
packet-beta
0-7: "State"
```

#### Smart ventilation

cmd `0x2d`, length 1 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: the micom's answer to each climate-smart-ventilation write, echoing its value

| Field | At | Enum |
| --- | --- | --- |
| State | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "State"
```

#### Automatic dehumidify

cmd `0x3a`, length 1 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08: the micom's answer to each climate-auto-dehumidify write, echoing its value

| Field | At | Enum |
| --- | --- | --- |
| State | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "State"
```

#### DATC_WshFldUSMSta

cmd `0x3c`, length 1 · 🟢 captured

> stock UNIDatcProtocol TE_RX_IL ordinal 60 (func 0xc33c); the EV6 firmware sends it in emulation when CAN 0x427 byte 4 bits 6..7 changes; micom-tap on an EV6 (2026-12-08): the micom's answer to each climate-recirculate-on-washer write, echoing its value

| Field | At | Enum |
| --- | --- | --- |
| DATC_WshFldUSMSta | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "DATC_WshFldUSMSta"
```

#### DATC_FrontBlwAutoDisp

cmd `0x3f`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 63 (func 0xc33f); the EV6 firmware sends it in emulation when CAN 0x384 byte 4 bits 6..7 changes

| Field | At |
| --- | --- |
| DATC_FrontBlwAutoDisp | byte 0 |

```mermaid
packet-beta
0-7: "DATC_FrontBlwAutoDisp"
```

#### CF_DATC_Option4

cmd `0x44`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 68 (func 0xc344); the EV6 firmware sends it in emulation when CAN 0x3B2 byte 6 bits 4..7 changes

| Field | At |
| --- | --- |
| CF_DATC_Option4 | byte 0 |

```mermaid
packet-beta
0-7: "CF_DATC_Option4"
```

#### DATC_ArClnSmblTyp

cmd `0x45`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 69 (func 0xc345); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 6 bits 0..2 changes

| Field | At |
| --- | --- |
| DATC_ArClnSmblTyp | byte 0 |

```mermaid
packet-beta
0-7: "DATC_ArClnSmblTyp"
```

#### DATC_ArClnStepClr

cmd `0x46`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 70 (func 0xc346); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 5 bits 4..7 changes

| Field | At |
| --- | --- |
| DATC_ArClnStepClr | byte 0 |

```mermaid
packet-beta
0-7: "DATC_ArClnStepClr"
```

#### DATC_ArClnSysOSD

cmd `0x47`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 71 (func 0xc347); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 5 bits 0..3 changes

| Field | At |
| --- | --- |
| DATC_ArClnSysOSD | byte 0 |

```mermaid
packet-beta
0-7: "DATC_ArClnSysOSD"
```

#### DATC_Opt5Typ

cmd `0x4b`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 75 (func 0xc34b); the EV6 firmware sends it in emulation when CAN 0x42A byte 5 bits 4..7 changes

| Field | At |
| --- | --- |
| DATC_Opt5Typ | byte 0 |

```mermaid
packet-beta
0-7: "DATC_Opt5Typ"
```

#### DATC_AfterBlowUSMSta

cmd `0x4c`, length 1 · 🟢 captured

> micom-tap on an EV6 (2026-12-08): the micom's answer to each climate-ac-auto-dry write, echoing its value; stock UNIDatcProtocol TE_RX_IL ordinal 76 (func 0xc34c); the EV6 firmware sends it in emulation when CAN 0x3B1 byte 6 bits 4..5 changes

| Field | At | Enum |
| --- | --- | --- |
| DATC_AfterBlowUSMSta | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "DATC_AfterBlowUSMSta"
```

#### DATC_ArClnIND

cmd `0x53`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 83 (func 0xc353); the EV6 firmware sends it in emulation when CAN 0x383 byte 6 bits 6..7 changes

| Field | At |
| --- | --- |
| DATC_ArClnIND | byte 0 |

```mermaid
packet-beta
0-7: "DATC_ArClnIND"
```

#### DATC_Type2_NEW

cmd `0x55`, length 2 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 85 (func 0xc355); the EV6 firmware sends it in emulation when CAN 0x34B bytes 6..7 change (payload byte 0 is CAN byte 7)

| Field | At | Type |
| --- | --- | --- |
| DATC_Type2_NEW | byte 0 | u16 little |

```mermaid
packet-beta
0-15: "DATC_Type2_NEW"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### C_SMKTeleEngineRunning

cmd `0x09`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 9 (func 0xc409); the EV6 firmware sends it in emulation when CAN 0x444 byte 7 bits 0..1 changes; stock HKMC_TAppService treats 1 as a remote (smart key or telematics) engine start running, and uses it with the ignition on and the key not in ACC; other values are not running (it starts at -1, unset)

| Field | At | Enum |
| --- | --- | --- |
| C_SMKTeleEngineRunning | byte 0 | smk_engine |

```mermaid
packet-beta
0-7: "C_SMKTeleEngineRunning"
```

#### C_BAlarmState

cmd `0x0a`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 10 (func 0xc40a); the EV6 firmware sends it in emulation when CAN 0x3E0 byte 2 bits 0..3 changes

| Field | At |
| --- | --- |
| C_BAlarmState | byte 0 |

```mermaid
packet-beta
0-7: "C_BAlarmState"
```

#### C_PanicState

cmd `0x0b`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 11 (func 0xc40b); the EV6 firmware sends it in emulation when CAN 0x3E0 byte 2 bits 6..7 changes

| Field | At |
| --- | --- |
| C_PanicState | byte 0 |

```mermaid
packet-beta
0-7: "C_PanicState"
```

#### C_RrSeatRemindAlarm

cmd `0x12`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 18 (func 0xc412); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 4 bits 5..6 changes

| Field | At |
| --- | --- |
| C_RrSeatRemindAlarm | byte 0 |

```mermaid
packet-beta
0-7: "C_RrSeatRemindAlarm"
```

#### C_DrvSeatHeatOption

cmd `0x18`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 24 (func 0xc418); the EV6 firmware sends it in emulation when CAN 0x496 byte 0 bits 0..2 changes

| Field | At |
| --- | --- |
| C_DrvSeatHeatOption | byte 0 |

```mermaid
packet-beta
0-7: "C_DrvSeatHeatOption"
```

#### C_AstSeatHeatOption

cmd `0x1a`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 26 (func 0xc41a); the EV6 firmware sends it in emulation when CAN 0x475 byte 0 bits 0..2 changes

| Field | At |
| --- | --- |
| C_AstSeatHeatOption | byte 0 |

```mermaid
packet-beta
0-7: "C_AstSeatHeatOption"
```

#### C_RLSeatHeatOption

cmd `0x1c`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 28 (func 0xc41c); the EV6 firmware sends it in emulation when CAN 0x438 byte 0 bits 0..2 changes

| Field | At |
| --- | --- |
| C_RLSeatHeatOption | byte 0 |

```mermaid
packet-beta
0-7: "C_RLSeatHeatOption"
```

#### C_RRSeatHeatOption

cmd `0x1e`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 30 (func 0xc41e); the EV6 firmware sends it in emulation when CAN 0x453 byte 0 bits 0..2 changes

| Field | At |
| --- | --- |
| C_RRSeatHeatOption | byte 0 |

```mermaid
packet-beta
0-7: "C_RRSeatHeatOption"
```

#### C_SafetyWDWOpt

cmd `0x2c`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 44 (func 0xc42c); the EV6 firmware sends it in emulation when CAN 0x442 byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| C_SafetyWDWOpt | byte 0 |

```mermaid
packet-beta
0-7: "C_SafetyWDWOpt"
```

#### C_IMSOption

cmd `0x2d`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 45 (func 0xc42d); the EV6 firmware sends it in emulation when CAN 0x386 byte 1 bits 0..0 changes

| Field | At |
| --- | --- |
| C_IMSOption | byte 0 |

```mermaid
packet-beta
0-7: "C_IMSOption"
```

#### C_FOBBatteryStatusInfo

cmd `0x2f`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 47 (func 0xc42f); the EV6 firmware sends it in emulation when CAN 0x445 byte 3 bits 0..1 changes; stock HKMC_TAppService reports smartKeyBatteryWarning true for 1, nothing for 3 and false otherwise, so 1 is the fob battery low and 3 not available

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| C_FOBBatteryStatusInfo | byte 0 | warning_flag | invalid 3 |

```mermaid
packet-beta
0-7: "C_FOBBatteryStatusInfo"
```

#### C_BrakeFluidSw

cmd `0x30`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 48 (func 0xc430); the EV6 firmware sends it in emulation when CAN 0x411 byte 4 bits 6..7 changes; stock HKMC_TAppService reads it with the same rule as the fob battery: 1 is the warning (breakOilStatus), 3 not available

| Field | At | Enum | Notes |
| --- | --- | --- | --- |
| C_BrakeFluidSw | byte 0 | warning_flag | invalid 3 |

```mermaid
packet-beta
0-7: "C_BrakeFluidSw"
```

#### C_DrvWindowOpenState

cmd `0x31`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 49 (func 0xc431); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 0..1 changes

| Field | At |
| --- | --- |
| C_DrvWindowOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_DrvWindowOpenState"
```

#### C_AstWindowOpenState

cmd `0x32`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 50 (func 0xc432); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 2..3 changes

| Field | At |
| --- | --- |
| C_AstWindowOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_AstWindowOpenState"
```

#### C_RLWindowOpenState

cmd `0x33`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 51 (func 0xc433); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| C_RLWindowOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RLWindowOpenState"
```

#### C_RRWindowOpenState

cmd `0x34`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 52 (func 0xc434); the EV6 firmware sends it in emulation when CAN 0x442 byte 4 bits 6..7 changes

| Field | At |
| --- | --- |
| C_RRWindowOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RRWindowOpenState"
```

#### C_StrgWhlHeatingOpt

cmd `0x3b`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 59 (func 0xc43b); the EV6 firmware sends it in emulation when CAN 0x48F byte 4 bits 0..0 changes

| Field | At |
| --- | --- |
| C_StrgWhlHeatingOpt | byte 0 |

```mermaid
packet-beta
0-7: "C_StrgWhlHeatingOpt"
```

#### CCM_Evse_ID1

cmd `0x46`, length 5 · 🟡 code

> stock BODY TE_RX_IL ordinal 70 (func 0xc446); the EV6 firmware sends it in emulation when CAN 0x356 bytes 3..7 change (payload byte i is CAN byte 7-i, so little-endian hex reads in CAN order)

| Field | At | Type |
| --- | --- | --- |
| CCM_Evse_ID1 | byte 0 | str little |

```mermaid
packet-beta
0-39: "CCM_Evse_ID1"
```

#### CCM_Evse_ID2

cmd `0x47`, length 5 · 🟡 code

> stock BODY TE_RX_IL ordinal 71 (func 0xc447); the EV6 firmware sends it in emulation when CAN 0x357 bytes 0..4 change (payload byte i is CAN byte 4-i, so little-endian hex reads in CAN order)

| Field | At | Type |
| --- | --- | --- |
| CCM_Evse_ID2 | byte 0 | str little |

```mermaid
packet-beta
0-39: "CCM_Evse_ID2"
```

#### CDM_HS_OptTyp

cmd `0x48`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 72 (func 0xc448); the EV6 firmware sends it in emulation when CAN 0x3AA byte 4 bits 6..7 changes

| Field | At |
| --- | --- |
| CDM_HS_OptTyp | byte 0 |

```mermaid
packet-beta
0-7: "CDM_HS_OptTyp"
```

#### CDM_HS_WarnMsg

cmd `0x4a`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 74 (func 0xc44a); the EV6 firmware sends it in emulation when CAN 0x3AA byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| CDM_HS_WarnMsg | byte 0 |

```mermaid
packet-beta
0-7: "CDM_HS_WarnMsg"
```

#### ICU_BattAutoCutPreWrng

cmd `0x4b`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 75 (func 0xc44b); the EV6 firmware sends it in emulation when CAN 0x48F byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| ICU_BattAutoCutPreWrng | byte 0 |

```mermaid
packet-beta
0-7: "ICU_BattAutoCutPreWrng"
```

#### ICU_BattMngAlert

cmd `0x4c`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 76 (func 0xc44c); the EV6 firmware sends it in emulation when CAN 0x405 byte 6 bits 0..7 changes

| Field | At |
| --- | --- |
| ICU_BattMngAlert | byte 0 |

```mermaid
packet-beta
0-7: "ICU_BattMngAlert"
```

#### ROA_RrStRmndAlrm

cmd `0x4d`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 77 (func 0xc44d); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 3 bits 0..2 changes

| Field | At |
| --- | --- |
| ROA_RrStRmndAlrm | byte 0 |

```mermaid
packet-beta
0-7: "ROA_RrStRmndAlrm"
```

#### IBU_RrStRmndAlrmSta

cmd `0x4e`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 78 (func 0xc44e); the EV6 firmware sends it in emulation when CAN 0x3E2 byte 5 bits 6..7 changes

| Field | At |
| --- | --- |
| IBU_RrStRmndAlrmSta | byte 0 |

```mermaid
packet-beta
0-7: "IBU_RrStRmndAlrmSta"
```

#### Warn_ROA_RrStRmndSysSta

cmd `0x4f`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 79 (func 0xc44f); the EV6 firmware sends it in emulation when CAN 0x3C0 byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| Warn_ROA_RrStRmndSysSta | byte 0 |

```mermaid
packet-beta
0-7: "Warn_ROA_RrStRmndSysSta"
```

#### C_SafetyWDWOpt2

cmd `0x55`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 85 (func 0xc455); the EV6 firmware sends it in emulation when CAN 0xFF byte 6 bits 1..3 changes

| Field | At |
| --- | --- |
| C_SafetyWDWOpt2 | byte 0 |

```mermaid
packet-beta
0-7: "C_SafetyWDWOpt2"
```

#### VCMS_ChgPwrDerating

cmd `0x5a`, length 1 · 🟡 code

> stock BODY TE_RX_IL ordinal 90 (func 0xc45a); the EV6 firmware sends it in emulation when CAN 0x30C byte 0 bits 0..1 changes

| Field | At |
| --- | --- |
| VCMS_ChgPwrDerating | byte 0 |

```mermaid
packet-beta
0-7: "VCMS_ChgPwrDerating"
```

### gear_node

`50 c4 00 d0`: micomd capture, 2026-11-10, P/D/N/R shifts

#### AVM_Option

cmd `0x07`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 7 (func 0xd007); the EV6 firmware sends it in emulation when CAN 0x477 byte 4 bits 0..3 changes

| Field | At |
| --- | --- |
| AVM_Option | byte 0 |

```mermaid
packet-beta
0-7: "AVM_Option"
```

#### AVM_Btn_Show

cmd `0x0c`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 12 (func 0xd00c); the EV6 firmware sends it in emulation when CAN 0x477 byte 4 bits 4..5 changes

| Field | At |
| --- | --- |
| AVM_Btn_Show | byte 0 |

```mermaid
packet-beta
0-7: "AVM_Btn_Show"
```

#### Lamp_RrTrnSigLmpLftOpnSta

cmd `0x12`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 18 (func 0xd012); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 2..3 changes

| Field | At |
| --- | --- |
| Lamp_RrTrnSigLmpLftOpnSta | byte 0 |

```mermaid
packet-beta
0-7: "Lamp_RrTrnSigLmpLftOpnSta"
```

#### Lamp_RrTrnSigLmpRtOpnSta

cmd `0x13`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 19 (func 0xd013); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 4..5 changes

| Field | At |
| --- | --- |
| Lamp_RrTrnSigLmpRtOpnSta | byte 0 |

```mermaid
packet-beta
0-7: "Lamp_RrTrnSigLmpRtOpnSta"
```

#### Lamp_FrTrnSigLmpLftOpnSta

cmd `0x14`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 20 (func 0xd014); the EV6 firmware sends it in emulation when CAN 0x416 byte 6 bits 6..7 changes

| Field | At |
| --- | --- |
| Lamp_FrTrnSigLmpLftOpnSta | byte 0 |

```mermaid
packet-beta
0-7: "Lamp_FrTrnSigLmpLftOpnSta"
```

#### Lamp_FrTrnSigLmpRtOpnSta

cmd `0x15`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 21 (func 0xd015); the EV6 firmware sends it in emulation when CAN 0x416 byte 7 bits 0..1 changes

| Field | At |
| --- | --- |
| Lamp_FrTrnSigLmpRtOpnSta | byte 0 |

```mermaid
packet-beta
0-7: "Lamp_FrTrnSigLmpRtOpnSta"
```

#### SVM_CaptureModeState

cmd `0x16`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 22 (func 0xd016); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_CaptureModeState | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CaptureModeState"
```

#### SVM_CaptureModeViewState

cmd `0x17`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 23 (func 0xd017); the EV6 firmware sends it in emulation when CAN 0x409 byte 7 bits 0..2 changes

| Field | At |
| --- | --- |
| SVM_CaptureModeViewState | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CaptureModeViewState"
```

#### SVM_Typ

cmd `0x18`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 24 (func 0xd018); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 0..3 changes

| Field | At |
| --- | --- |
| SVM_Typ | byte 0 |

```mermaid
packet-beta
0-7: "SVM_Typ"
```

#### SVM_Typ2

cmd `0x19`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 25 (func 0xd019); the EV6 firmware sends it in emulation when CAN 0x409 byte 7 bits 3..6 changes

| Field | At |
| --- | --- |
| SVM_Typ2 | byte 0 |

```mermaid
packet-beta
0-7: "SVM_Typ2"
```

#### SVM_PhoneLimitFR_YawLft

cmd `0x26`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 38 (func 0xd026); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 0 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_YawLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_YawLft"
```

#### SVM_PhoneLimitFR_YawRt

cmd `0x27`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 39 (func 0xd027); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 0 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_YawRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_YawRt"
```

#### SVM_PhoneLimitFR_TiltUp

cmd `0x28`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 40 (func 0xd028); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 1 bits 4..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_TiltUp | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_TiltUp"
```

#### SVM_PhoneLimitFR_TiltDnCtr

cmd `0x29`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 41 (func 0xd029); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 2 bits 2..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_TiltDnCtr | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_TiltDnCtr"
```

#### SVM_PhoneLimitFR_TiltDnLft

cmd `0x2a`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 42 (func 0xd02a); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 3 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_TiltDnLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_TiltDnLft"
```

#### SVM_PhoneLimitFR_TiltDnRt

cmd `0x2b`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 43 (func 0xd02b); the EV6 firmware sends it in emulation when CAN 0x3A8 byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitFR_TiltDnRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitFR_TiltDnRt"
```

#### SVM_PhoneLimitRR_YawLft

cmd `0x2c`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 44 (func 0xd02c); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 0 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_YawLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_YawLft"
```

#### SVM_PhoneLimitRR_YawRt

cmd `0x2d`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 45 (func 0xd02d); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 0 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_YawRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_YawRt"
```

#### SVM_PhoneLimitRR_TiltUp

cmd `0x2e`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 46 (func 0xd02e); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 1 bits 4..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_TiltUp | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_TiltUp"
```

#### SVM_PhoneLimitRR_TiltDnCtr

cmd `0x2f`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 47 (func 0xd02f); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 2 bits 2..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_TiltDnCtr | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_TiltDnCtr"
```

#### SVM_PhoneLimitRR_TiltDnLft

cmd `0x30`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 48 (func 0xd030); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 3 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_TiltDnLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_TiltDnLft"
```

#### SVM_PhoneLimitRR_TiltDnRt

cmd `0x31`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 49 (func 0xd031); the EV6 firmware sends it in emulation when CAN 0x3A9 byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRR_TiltDnRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRR_TiltDnRt"
```

#### SVM_PhoneLimitLH_YawLft

cmd `0x32`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 50 (func 0xd032); the EV6 firmware sends it in emulation when CAN 0x3AC byte 0 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_YawLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_YawLft"
```

#### SVM_PhoneLimitLH_YawRt

cmd `0x33`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 51 (func 0xd033); the EV6 firmware sends it in emulation when CAN 0x3AC byte 0 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_YawRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_YawRt"
```

#### SVM_PhoneLimitLH_TiltUp

cmd `0x34`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 52 (func 0xd034); the EV6 firmware sends it in emulation when CAN 0x3AC byte 1 bits 4..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_TiltUp | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_TiltUp"
```

#### SVM_PhoneLimitLH_TiltDnCtr

cmd `0x35`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 53 (func 0xd035); the EV6 firmware sends it in emulation when CAN 0x3AC byte 2 bits 2..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_TiltDnCtr | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_TiltDnCtr"
```

#### SVM_PhoneLimitLH_TiltDnLft

cmd `0x36`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 54 (func 0xd036); the EV6 firmware sends it in emulation when CAN 0x3AC byte 3 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_TiltDnLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_TiltDnLft"
```

#### SVM_PhoneLimitLH_TiltDnRt

cmd `0x37`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 55 (func 0xd037); the EV6 firmware sends it in emulation when CAN 0x3AC byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitLH_TiltDnRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitLH_TiltDnRt"
```

#### SVM_PhoneLimitRH_YawLft

cmd `0x38`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 56 (func 0xd038); the EV6 firmware sends it in emulation when CAN 0x3AD byte 0 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_YawLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_YawLft"
```

#### SVM_PhoneLimitRH_YawRt

cmd `0x39`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 57 (func 0xd039); the EV6 firmware sends it in emulation when CAN 0x3AD byte 0 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_YawRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_YawRt"
```

#### SVM_PhoneLimitRH_TiltUp

cmd `0x3a`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 58 (func 0xd03a); the EV6 firmware sends it in emulation when CAN 0x3AD byte 1 bits 4..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_TiltUp | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_TiltUp"
```

#### SVM_PhoneLimitRH_TiltDnCtr

cmd `0x3b`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 59 (func 0xd03b); the EV6 firmware sends it in emulation when CAN 0x3AD byte 2 bits 2..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_TiltDnCtr | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_TiltDnCtr"
```

#### SVM_PhoneLimitRH_TiltDnLft

cmd `0x3c`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 60 (func 0xd03c); the EV6 firmware sends it in emulation when CAN 0x3AD byte 3 bits 0..5 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_TiltDnLft | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_TiltDnLft"
```

#### SVM_PhoneLimitRH_TiltDnRt

cmd `0x3d`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 61 (func 0xd03d); the EV6 firmware sends it in emulation when CAN 0x3AD byte 3 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_PhoneLimitRH_TiltDnRt | byte 0 |

```mermaid
packet-beta
0-7: "SVM_PhoneLimitRH_TiltDnRt"
```

#### AVM_ZoomBtn_State

cmd `0x3e`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 62 (func 0xd03e); the EV6 firmware sends it in emulation when CAN 0x409 byte 0 bits 4..5 changes

| Field | At |
| --- | --- |
| AVM_ZoomBtn_State | byte 0 |

```mermaid
packet-beta
0-7: "AVM_ZoomBtn_State"
```

#### Mirror_OSMirFldOpt

cmd `0x3f`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 63 (func 0xd03f); the EV6 firmware sends it in emulation when CAN 0x401 byte 2 bits 0..1 changes

| Field | At |
| --- | --- |
| Mirror_OSMirFldOpt | byte 0 |

```mermaid
packet-beta
0-7: "Mirror_OSMirFldOpt"
```

#### SVM_FrViewBtn_Sta

cmd `0x42`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 66 (func 0xd042); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 0..2 changes

| Field | At |
| --- | --- |
| SVM_FrViewBtn_Sta | byte 0 |

```mermaid
packet-beta
0-7: "SVM_FrViewBtn_Sta"
```

#### SVM_RrViewBtn_Sta

cmd `0x43`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 67 (func 0xd043); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 3..5 changes

| Field | At |
| --- | --- |
| SVM_RrViewBtn_Sta | byte 0 |

```mermaid
packet-beta
0-7: "SVM_RrViewBtn_Sta"
```

#### SVM_DRVViewBtn_Sta

cmd `0x44`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 68 (func 0xd044); the EV6 firmware sends it in emulation when CAN 0x476 byte 2 bits 6..7 changes

| Field | At |
| --- | --- |
| SVM_DRVViewBtn_Sta | byte 0 |

```mermaid
packet-beta
0-7: "SVM_DRVViewBtn_Sta"
```

### body

`44 c1 00 c4`: doors; repeats seat heat and windows

#### Batt_SoCWarningAlertMsgReq

cmd `0x13`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 19 (func 0xc413); the EV6 firmware sends it in emulation when CAN 0x418 changes

| Field | At |
| --- | --- |
| Batt_SoCWarningAlertMsgReq | byte 0 |

```mermaid
packet-beta
0-7: "Batt_SoCWarningAlertMsgReq"
```

#### ICUPowerAutoCutMode

cmd `0x15`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 21 (func 0xc415); the EV6 firmware sends it in emulation when CAN 0x418 changes

| Field | At |
| --- | --- |
| ICUPowerAutoCutMode | byte 0 |

```mermaid
packet-beta
0-7: "ICUPowerAutoCutMode"
```

#### Batt_SoCWarningValue

cmd `0x16`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 22 (func 0xc416); the EV6 firmware sends it in emulation when CAN 0x48F changes

| Field | At |
| --- | --- |
| Batt_SoCWarningValue | byte 0 |

```mermaid
packet-beta
0-7: "Batt_SoCWarningValue"
```

#### CF_Clu_SPEED_UNIT

cmd `0x21`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 33 (func 0xc421); the EV6 firmware sends it in emulation when CAN 0x1AB changes

| Field | At |
| --- | --- |
| CF_Clu_SPEED_UNIT | byte 0 |

```mermaid
packet-beta
0-7: "CF_Clu_SPEED_UNIT"
```

#### C_RLWindowActState

cmd `0x28`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 40 (func 0xc428); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RLWindowActState | byte 0 |

```mermaid
packet-beta
0-7: "C_RLWindowActState"
```

#### C_RRWindowActState

cmd `0x29`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 41 (func 0xc429); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RRWindowActState | byte 0 |

```mermaid
packet-beta
0-7: "C_RRWindowActState"
```

#### C_RLWdwDetailOpenState

cmd `0x2a`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 42 (func 0xc42a); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RLWdwDetailOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RLWdwDetailOpenState"
```

#### C_RRWdwDetailOpenState

cmd `0x2b`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 43 (func 0xc42b); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RRWdwDetailOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RRWdwDetailOpenState"
```

#### Warn_SunRoofOpnSta

cmd `0x2e`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 46 (func 0xc42e); the EV6 firmware sends it in emulation when CAN 0x422 changes

| Field | At |
| --- | --- |
| Warn_SunRoofOpnSta | byte 0 |

```mermaid
packet-beta
0-7: "Warn_SunRoofOpnSta"
```

#### CF_Bms_BatEvtAlarm

cmd `0x3d`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 61 (func 0xc43d); the EV6 firmware sends it in emulation when CAN 0x237 or 0x490 changes

| Field | At |
| --- | --- |
| CF_Bms_BatEvtAlarm | byte 0 |

```mermaid
packet-beta
0-7: "CF_Bms_BatEvtAlarm"
```

#### DVRS_Prk_Crash_Prk

cmd `0x3e`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 62 (func 0xc43e); the EV6 firmware sends it in emulation when CAN 0x3EA changes

| Field | At |
| --- | --- |
| DVRS_Prk_Crash_Prk | byte 0 |

```mermaid
packet-beta
0-7: "DVRS_Prk_Crash_Prk"
```

#### DVRS_Prk_Crash_Event_Count

cmd `0x3f`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 63 (func 0xc43f); the EV6 firmware sends it in emulation when CAN 0x3EA changes

| Field | At |
| --- | --- |
| DVRS_Prk_Crash_Event_Count | byte 0 |

```mermaid
packet-beta
0-7: "DVRS_Prk_Crash_Event_Count"
```

#### DVRS_Prk_time

cmd `0x40`, length 1 · 🟡 code

> stock BODY\$Bcan\$TE_RX_IL ordinal 64 (func 0xc440); the EV6 firmware sends it in emulation when CAN 0x3EA changes

| Field | At |
| --- | --- |
| DVRS_Prk_time | byte 0 |

```mermaid
packet-beta
0-7: "DVRS_Prk_time"
```

### climate_panel

`43 c2 00 c3`

#### DATC_Text_PopupReq

cmd `0x10`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 16 (func 0xc310); the EV6 firmware sends it in emulation when CAN 0x3B2 changes

| Field | At |
| --- | --- |
| DATC_Text_PopupReq | byte 0 |

```mermaid
packet-beta
0-7: "DATC_Text_PopupReq"
```

#### DATC_SmartVentDisp

cmd `0x17`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 23 (func 0xc317); the EV6 firmware sends it in emulation when CAN 0x383 changes

| Field | At |
| --- | --- |
| DATC_SmartVentDisp | byte 0 |

```mermaid
packet-beta
0-7: "DATC_SmartVentDisp"
```

#### DATC_TempDisp_Sts

cmd `0x32`, length 1 · 🟡 code

> stock UNIDatcProtocol TE_RX_IL ordinal 50 (func 0xc332); the EV6 firmware sends it in emulation when CAN 0x380 changes

| Field | At |
| --- | --- |
| DATC_TempDisp_Sts | byte 0 |

```mermaid
packet-beta
0-7: "DATC_TempDisp_Sts"
```

### seat_node

`55 ca 00 d5`: seat heat; the driver's door switches

#### C_SunroofOpt

cmd `0x00`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 0 (func 0xd500); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_SunroofOpt | byte 0 |

```mermaid
packet-beta
0-7: "C_SunroofOpt"
```

#### C_GlassPositionState

cmd `0x01`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 1 (func 0xd501); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_GlassPositionState | byte 0 |

```mermaid
packet-beta
0-7: "C_GlassPositionState"
```

#### C_GlassErrorState

cmd `0x02`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 2 (func 0xd502); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_GlassErrorState | byte 0 |

```mermaid
packet-beta
0-7: "C_GlassErrorState"
```

#### C_BlindPositionState

cmd `0x03`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 3 (func 0xd503); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_BlindPositionState | byte 0 |

```mermaid
packet-beta
0-7: "C_BlindPositionState"
```

#### C_BlindErrorState

cmd `0x04`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 4 (func 0xd504); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_BlindErrorState | byte 0 |

```mermaid
packet-beta
0-7: "C_BlindErrorState"
```

#### C_SafetyWDWOpt (seat node)

cmd `0x05`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 5 (func 0xd505); the EV6 firmware sends it in emulation when CAN 0x442 changes

| Field | At |
| --- | --- |
| C_SafetyWDWOpt | byte 0 |

```mermaid
packet-beta
0-7: "C_SafetyWDWOpt"
```

#### C_RLWdwDetailOpenState (seat node)

cmd `0x0c`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 12 (func 0xd50c); the EV6 firmware sends it in emulation when CAN 0x442 or 0x464 changes

| Field | At |
| --- | --- |
| C_RLWdwDetailOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RLWdwDetailOpenState"
```

#### C_RLWindowActState (seat node)

cmd `0x0e`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 14 (func 0xd50e); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RLWindowActState | byte 0 |

```mermaid
packet-beta
0-7: "C_RLWindowActState"
```

#### C_RRWdwDetailOpenState (seat node)

cmd `0x0f`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 15 (func 0xd50f); the EV6 firmware sends it in emulation when CAN 0x442 or 0x464 changes

| Field | At |
| --- | --- |
| C_RRWdwDetailOpenState | byte 0 |

```mermaid
packet-beta
0-7: "C_RRWdwDetailOpenState"
```

#### C_RRWindowActState (seat node)

cmd `0x11`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 17 (func 0xd511); the EV6 firmware sends it in emulation when CAN 0x464 changes

| Field | At |
| --- | --- |
| C_RRWindowActState | byte 0 |

```mermaid
packet-beta
0-7: "C_RRWindowActState"
```

#### C_IMSOption (seat node)

cmd `0x12`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 18 (func 0xd512); the EV6 firmware sends it in emulation when CAN 0x386 changes

| Field | At |
| --- | --- |
| C_IMSOption | byte 0 |

```mermaid
packet-beta
0-7: "C_IMSOption"
```

#### C_PTGMOpt

cmd `0x14`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 20 (func 0xd514); the EV6 firmware sends it in emulation when CAN 0x3A6 changes

| Field | At |
| --- | --- |
| C_PTGMOpt | byte 0 |

```mermaid
packet-beta
0-7: "C_PTGMOpt"
```

#### C_PTGAntiPinchSnsr

cmd `0x15`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 21 (func 0xd515); the EV6 firmware sends it in emulation when CAN 0x3A6 changes

| Field | At |
| --- | --- |
| C_PTGAntiPinchSnsr | byte 0 |

```mermaid
packet-beta
0-7: "C_PTGAntiPinchSnsr"
```

#### C_PTGCmdWarn

cmd `0x16`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 22 (func 0xd516); the EV6 firmware sends it in emulation when CAN 0x3A6 changes

| Field | At |
| --- | --- |
| C_PTGCmdWarn | byte 0 |

```mermaid
packet-beta
0-7: "C_PTGCmdWarn"
```

#### C_PTGOpnClsState

cmd `0x17`, length 1 · 🟡 code

> stock UNIVRProtocol TE_RX_IL ordinal 23 (func 0xd517); the EV6 firmware sends it in emulation when CAN 0x3A6 changes

| Field | At |
| --- | --- |
| C_PTGOpnClsState | byte 0 |

```mermaid
packet-beta
0-7: "C_PTGOpnClsState"
```

### gear_node

`50 c4 00 d0`: micomd capture, 2026-11-10, P/D/N/R shifts

#### AVM_View

cmd `0x01`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 1 (func 0xd001); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_View | byte 0 |

```mermaid
packet-beta
0-7: "AVM_View"
```

#### AVM_Display_Message

cmd `0x03`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 3 (func 0xd003); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_Display_Message | byte 0 |

```mermaid
packet-beta
0-7: "AVM_Display_Message"
```

#### AVM_HU_RearView_Option

cmd `0x09`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 9 (func 0xd009); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_HU_RearView_Option | byte 0 |

```mermaid
packet-beta
0-7: "AVM_HU_RearView_Option"
```

#### AVM_HU_FrontView_Option

cmd `0x0a`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 10 (func 0xd00a); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_HU_FrontView_Option | byte 0 |

```mermaid
packet-beta
0-7: "AVM_HU_FrontView_Option"
```

#### AVM_Option2

cmd `0x10`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 16 (func 0xd010); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_Option2 | byte 0 |

```mermaid
packet-beta
0-7: "AVM_Option2"
```

#### AVM_HU_TopView_Option

cmd `0x11`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 17 (func 0xd011); the EV6 firmware sends it in emulation when CAN 0x477 changes

| Field | At |
| --- | --- |
| AVM_HU_TopView_Option | byte 0 |

```mermaid
packet-beta
0-7: "AVM_HU_TopView_Option"
```

#### SVM_CamAngle_FRPitch

cmd `0x1a`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 26 (func 0xd01a); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_FRPitch | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_FRPitch"
```

#### SVM_CamAngle_RRPitch

cmd `0x1b`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 27 (func 0xd01b); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_RRPitch | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_RRPitch"
```

#### SVM_CamAngle_LHPitch

cmd `0x1c`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 28 (func 0xd01c); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_LHPitch | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_LHPitch"
```

#### SVM_CamAngle_LHYaw

cmd `0x1d`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 29 (func 0xd01d); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_LHYaw | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_LHYaw"
```

#### SVM_CamAngle_LHRoll

cmd `0x1e`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 30 (func 0xd01e); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_LHRoll | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_LHRoll"
```

#### SVM_CamAngle_RHPitch

cmd `0x1f`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 31 (func 0xd01f); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_RHPitch | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_RHPitch"
```

#### SVM_CamAngle_RHYaw

cmd `0x20`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 32 (func 0xd020); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_RHYaw | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_RHYaw"
```

#### SVM_CamAngle_RHRoll

cmd `0x21`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 33 (func 0xd021); the EV6 firmware sends it in emulation when CAN 0x409 changes

| Field | At |
| --- | --- |
| SVM_CamAngle_RHRoll | byte 0 |

```mermaid
packet-beta
0-7: "SVM_CamAngle_RHRoll"
```

#### SVM_TopViewInfoA

cmd `0x22`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 34 (func 0xd022); the EV6 firmware sends it in emulation when CAN 0x476 changes

| Field | At |
| --- | --- |
| SVM_TopViewInfoA | byte 0 |

```mermaid
packet-beta
0-7: "SVM_TopViewInfoA"
```

#### SVM_TopViewInfoB

cmd `0x23`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 35 (func 0xd023); the EV6 firmware sends it in emulation when CAN 0x476 changes

| Field | At |
| --- | --- |
| SVM_TopViewInfoB | byte 0 |

```mermaid
packet-beta
0-7: "SVM_TopViewInfoB"
```

#### SVM_TopViewInfoC

cmd `0x24`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 36 (func 0xd024); the EV6 firmware sends it in emulation when CAN 0x476 changes

| Field | At |
| --- | --- |
| SVM_TopViewInfoC | byte 0 |

```mermaid
packet-beta
0-7: "SVM_TopViewInfoC"
```

#### SVM_TopViewInfoD

cmd `0x25`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 37 (func 0xd025); the EV6 firmware sends it in emulation when CAN 0x476 changes

| Field | At |
| --- | --- |
| SVM_TopViewInfoD | byte 0 |

```mermaid
packet-beta
0-7: "SVM_TopViewInfoD"
```

#### SVM_Typ3

cmd `0x41`, length 1 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 65 (func 0xd041); the EV6 firmware sends it in emulation when CAN 0x476 changes

| Field | At |
| --- | --- |
| SVM_Typ3 | byte 0 |

```mermaid
packet-beta
0-7: "SVM_Typ3"
```

#### AVM_Version

cmd `0x0b`, length 2 · 🟡 code

> stock UNICameraProtocol TE_RX_IL ordinal 11 (func 0xd00b); the EV6 firmware sends it in emulation when CAN 0x477 changes, each byte from its own CAN byte

| Field | At | Type |
| --- | --- | --- |
| AVM_Version | byte 0 | u16 |

```mermaid
packet-beta
0-15: "AVM_Version"
```

### status_rx

`4d c3 00 cd`: micom-tap strace on an EV6, 2026-12-08: the brightness button

#### CF_CLU_WelcomeStartReq

cmd `0x01`, length 1 · 🟡 code

> stock UNIClusterProtocol TE_RX_IL ordinal 1 (func 0xcd01); the EV6 firmware sends it in emulation when CAN 0x478 changes

| Field | At |
| --- | --- |
| CF_CLU_WelcomeStartReq | byte 0 |

```mermaid
packet-beta
0-7: "CF_CLU_WelcomeStartReq"
```

### tmu_rx

`4b c5 00 cb`: stock TMUService (rcvId 0xc5)

#### TMU_eCall

cmd `0x00`, length 1 · 🟡 code

> stock TMUService TMU\$TMUcan RES_ECALL_STATE (func 0xcb00) -> mECallRequest; the EV6 firmware sends it in emulation when CAN 0x3E7 changes

| Field | At |
| --- | --- |
| TMU_eCall | byte 0 |

```mermaid
packet-beta
0-7: "TMU_eCall"
```

#### TMU_eCall_Fail

cmd `0x02`, length 1 · 🟡 code

> stock TMUService TMU\$TMUcan RES_ECALL_FAIL (func 0xcb02) -> mECallFailState; the EV6 firmware sends it in emulation when CAN 0x3E8 changes

| Field | At |
| --- | --- |
| TMU_eCall_Fail | byte 0 |

```mermaid
packet-beta
0-7: "TMU_eCall_Fail"
```

### active_sound

`57 cc 00 d7`: HKMC_VehicleSetting ActiveSoundService

#### ADP_MAKER_ID

cmd `0x01`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 1; the EV6 firmware sends it in emulation when CAN 0x61D changes

| Field | At |
| --- | --- |
| ADP_MAKER_ID | byte 0 |

```mermaid
packet-beta
0-7: "ADP_MAKER_ID"
```

#### ADP_SUPPORT_ACTIVE_SOUND

cmd `0x02`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 2; the EV6 firmware sends it in emulation when CAN 0x61D changes

| Field | At |
| --- | --- |
| ADP_SUPPORT_ACTIVE_SOUND | byte 0 |

```mermaid
packet-beta
0-7: "ADP_SUPPORT_ACTIVE_SOUND"
```

#### ADP_ASD_MASTER_VOLUME_STATE

cmd `0x03`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 3; the EV6 firmware sends it in emulation when CAN 0x61A changes

| Field | At |
| --- | --- |
| ADP_ASD_MASTER_VOLUME_STATE | byte 0 |

```mermaid
packet-beta
0-7: "ADP_ASD_MASTER_VOLUME_STATE"
```

#### ADP_EV_ASD_MODE_STATE

cmd `0x0b`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 11; the EV6 firmware sends it in emulation when CAN 0x61A changes

| Field | At |
| --- | --- |
| ADP_EV_ASD_MODE_STATE | byte 0 |

```mermaid
packet-beta
0-7: "ADP_EV_ASD_MODE_STATE"
```

#### ADP_EV_ASD_CUSTOM_MODE_STATE

cmd `0x0c`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 12; the EV6 firmware sends it in emulation when CAN 0x61A changes

| Field | At |
| --- | --- |
| ADP_EV_ASD_CUSTOM_MODE_STATE | byte 0 |

```mermaid
packet-beta
0-7: "ADP_EV_ASD_CUSTOM_MODE_STATE"
```

#### ADP_EV_ASD_CUSTOM_VOLUME_STATE

cmd `0x0d`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 13; the EV6 firmware sends it in emulation when CAN 0x61A changes

| Field | At |
| --- | --- |
| ADP_EV_ASD_CUSTOM_VOLUME_STATE | byte 0 |

```mermaid
packet-beta
0-7: "ADP_EV_ASD_CUSTOM_VOLUME_STATE"
```

#### ADP_EV_ASD_APS_STATE

cmd `0x0e`, length 1 · 🟡 code

> HKMC_VehicleSetting ActiveSoundService (rcvId 0xcc, funcH 0xd7), ActiveSoundUtils ADP_IL_M_* index 14; the EV6 firmware sends it in emulation when CAN 0x61A changes

| Field | At |
| --- | --- |
| ADP_EV_ASD_APS_STATE | byte 0 |

```mermaid
packet-beta
0-7: "ADP_EV_ASD_APS_STATE"
```

### system_rx

`01 8a 01 81`: the CPU-alive request

#### Smart IMS data

cmd `0x4b`, length ≥ 14 · 🟡 code

> stock SystemService SYS_IMS_DATA_M_RESP 0x814b -> ISmartIMSListener.onIMSDataReceived; layout of HKMC_VehicleSetting SmartIMSService.r() for CAN DB generation > 0 (another layout for 0); bytes 7, 8 and 10 unnamed; the relax warnings 1-5 pick a popup. In emulation CAN 0x386 bits 8..9 drive SmartIMSOption, 0x2A6 bits 0..2 the passenger relax warning

| Field | At | Type |
| --- | --- | --- |
| SmartIMSOption | byte 0 bits 7:4 |  |
| Exit condition | byte 0 bits 3:0 |  |
| HC IMS stage | byte 1 bits 7:4 |  |
| Smart IMS on | byte 1 bits 3:0 |  |
| IMS image DB | byte 2 |  |
| Height code | byte 3 bits 7:4 |  |
| Weight code | byte 3 bits 3:0 |  |
| Sit height | byte 4 | u16 |
| Memory P1 request | byte 6 bits 7:4 |  |
| Memory P2 request | byte 6 bits 3:0 |  |
| Playback P1 request | byte 9 bits 7:4 |  |
| Playback P2 request | byte 9 bits 3:0 |  |
| Memory set enable state | byte 11 bits 7:4 |  |
| Playback stop request | byte 11 bits 3:0 |  |
| Error warning | byte 12 bits 7:4 |  |
| Driver auto relax warning | byte 13 bits 7:4 |  |
| Passenger auto relax warning | byte 13 bits 3:0 |  |

#### Seat positioning

cmd `0x4f`, length ≥ 12 · 🟡 code

> stock SystemService SYS_SEAT_POSITIONING_M_RESP 0x814f -> onSeatPositioningDataReceived; layout of HKMC_VehicleSetting SmartIMSService for record type 0 and CAN DB generation > 0, names from its log strings; bytes 9 and 10 unread. In emulation CAN 0x387 bit 0 sets Driver slide forward, 0x386 bits 43..46 the byte 11 fields

| Field | At |
| --- | --- |
| Record type | byte 0 |
| Driver slide forward | byte 1 bits 7:6 |
| Driver slide backward | byte 1 bits 5:4 |
| Driver recline forward | byte 1 bits 3:2 |
| Driver recline backward | byte 1 bits 1:0 |
| Driver tilt up | byte 2 bits 7:6 |
| Driver tilt down | byte 2 bits 5:4 |
| Driver height up | byte 2 bits 3:2 |
| Driver height down | byte 2 bits 1:0 |
| Driver headrest up | byte 3 bits 7:6 |
| Driver headrest middle | byte 3 bits 5:4 |
| Driver headrest low | byte 3 bits 3:2 |
| Driver headrest default | byte 3 bits 1:0 |
| Driver bolster inflate | byte 4 bits 7:6 |
| Driver bolster default | byte 4 bits 5:4 |
| Driver shoulder forward | byte 4 bits 3:2 |
| Driver shoulder backward | byte 4 bits 1:0 |
| Driver cushion extension forward | byte 5 bits 7:6 |
| Driver cushion extension backward | byte 5 bits 5:4 |
| Driver lumbar up | byte 5 bits 3:2 |
| Driver lumbar middle | byte 5 bits 1:0 |
| Driver lumbar low | byte 6 bits 7:6 |
| Driver lumbar default | byte 6 bits 5:4 |
| PSM lumbar option | byte 6 bits 3:2 |
| DLCBU lumbar up | byte 7 bits 7:6 |
| DLCBU lumbar middle | byte 7 bits 5:4 |
| DLCBU lumbar low | byte 7 bits 3:2 |
| DLCBU lumbar default | byte 7 bits 1:0 |
| DLCBU bolster inflate | byte 8 bits 7:6 |
| DLCBU bolster default | byte 8 bits 5:4 |
| DLCBU cushion inflate display | byte 8 bits 3:2 |
| DLCBU cushion deflate display | byte 8 bits 1:0 |
| Driver leg rest up | byte 11 bits 7:6 |
| Driver leg rest down | byte 11 bits 5:4 |
| Driver relaxation tilt up | byte 11 bits 3:2 |
| Driver relaxation tilt down | byte 11 bits 1:0 |

#### Mood lamp status

cmd `0x5d`, length ≥ 9 · 🟡 code

> stock SystemService SYS_SML_STATUS_M_RESP 0x815d -> broadcast com.mobis.intent.action.SML_STATUS_CHANGED; layout of HKMC_VehicleSetting LightService for CAN DB generation > 0. In emulation from CAN 0x455: 10-bit colours, 5-bit brightness

| Field | At | Type |
| --- | --- | --- |
| Red | byte 0 | u16 |
| Green | byte 2 | u16 |
| Blue | byte 4 | u16 |
| Brightness | byte 6 |  |
| Driving value | byte 7 |  |
| Drive mode light | byte 8 |  |

```mermaid
packet-beta
0-15: "Red"
16-31: "Green"
32-47: "Blue"
48-55: "Brightness"
56-63: "Driving value"
64-71: "Drive mode light"
```

### camera

`01 c4 01 81`

#### RVM and AVM support

cmd `0x52`, length ≥ 6 · 🟡 code

> stock PgsService SYS_RVM_AVM_SUPPORT_M 0x8152: RVM support 1 = supported; RVM type flags 1 dynamic guideline, 2 driving rear view, 4 trailer view, 8 camera screen change; RVM type 2 1 DRVM soft key, 4 children school vehicle; Button state 1 off, 2 on; Rear view button state 1 rear top view, 2 rear view; the AVM/LVS path reads only AVM type (the SVM type). In emulation CAN 0x409 bits 0..3 drive AVM type, 0x415 the rest

| Field | At |
| --- | --- |
| RVM support | byte 0 |
| RVM type | byte 1 |
| AVM type | byte 2 |
| RVM type 2 | byte 3 |
| Button state | byte 4 |
| Rear view button state | byte 5 |

```mermaid
packet-beta
0-7: "RVM support"
8-15: "RVM type"
16-23: "AVM type"
24-31: "RVM type 2"
32-39: "Button state"
40-47: "Rear view button state"
```

#### ADAS parking option info

cmd `0x7c`, length 1 · 🟡 code

> stock PgsService SYS_ADAS_PRK_OPT_INFO_M 0x817c -> mIsADASPrkOptionInfo, 4 flags; 0x2 is PCA new spec (isSupportPcaNewSpec). In emulation from CAN 0x167 bits 48..51

| Field | At | Notes |
| --- | --- | --- |
| Options | byte 0 | invalid 15 |

```mermaid
packet-beta
0-7: "Options"
```

### rspa_rx

`13 94 01 93`: stock PgsService RSPA_INFO_M_RESP

#### RSPA info

cmd `0x02`, length 2 · 🟡 code

> stock PgsService RSPA_INFO_M_RESP 0x9302 -> onRspaInfoChanged(info, value); value codes per item in com.hkmc.pgs.RspaConstants. The answer to rspa-info-request. In emulation from CAN 0x16B

| Field | At | Enum |
| --- | --- | --- |
| Info | byte 0 | rspa_info |
| Value | byte 1 |  |

```mermaid
packet-beta
0-7: "Info"
8-15: "Value"
```

### dvrs_rx

`12 93 01 92`: stock DVRSService (rcvId 0x93)

#### DVRS status

cmd `0x03`, length ≥ 5 · 🟡 code

> stock DVRSService DVRS_STATUS_M_RESP 0x9203, the CAN DB generation 2 layout (generation 0 mirrors the bits); display request 5 starts a DVRS update, 8 a special mode. In emulation CAN 0x3EA byte for byte

| Field | At |
| --- | --- |
| Display request | byte 0 bits 7:4 |
| Recording normal | byte 0 bits 3:2 |
| Recording crash | byte 0 bits 1:0 |
| Recording manual | byte 1 bits 7:6 |
| Timelapse | byte 1 bits 5:4 |
| Recording normal, parked | byte 1 bits 3:2 |
| Recording crash, parked | byte 1 bits 1:0 |
| Parking time | byte 2 |
| Parked crash events | byte 3 |
| Beep sound | byte 4 bits 7:6 |
| Event sound | byte 4 bits 5:4 |

### usm_rx

`11 92 01 91`: stock USMService; deltas seen at IGN on

#### User profile phone number

cmd `0x19`, length 6 · 🟡 code

> stock USMService USM_UserProfile_Rx_NFC_1_Long_M 0x9119 -> strUserProfile_PhoneNumberOnWPC, the 48-bit little-endian number in hex. In emulation from CAN 0x430

| Field | At | Type |
| --- | --- | --- |
| Phone number | byte 0 | str little |

```mermaid
packet-beta
0-47: "Phone number"
```

## Messages to micom

### system_tx

`8a 01 01 01`: the CPU-alive reply

#### screensaver-status

cmd `0x49`, length 1 · 🟡 code

> stock SystemService.sendScreenSaverStatus: sendPacket(0x8a, 1, 0x0149, [status])

| Field | At |
| --- | --- |
| status | byte 0 |

```mermaid
packet-beta
0-7: "status"
```

### audio_tx

`85 02 01 02`: stock micomd strace, source switch

#### beep-volume

cmd `0x23`, length 1 · 🟡 code

> stock MicomAudioService AUDIO_SET_BEEP_VOLUME_C 0x0223 [level], from sendVolumeCommandToMicom, startAudioImplDSP and setRearSleepMode

| Field | At |
| --- | --- |
| level | byte 0 |

```mermaid
packet-beta
0-7: "level"
```

### system_tx

`8a 01 01 01`: the CPU-alive reply

#### fsoc-check-request

cmd `0x59`, length 0 · 🟡 code

> stock SystemService.requestFSOCCheck: sendPacket(0x8a, 1, 0x0159), a binder call from TAppService's provisioning; answered by FSOC check result (0x8159)

### audio_tx

`85 02 01 02`: stock micomd strace, source switch

#### beep

cmd `0x0c`, length 0 · 🟡 code

> stock MicomAudioService.beep: AUDIO_SET_BEEP_C 0x020c on each UI or key beep (type 5 sends 0x0235 instead); no answer

### tmu_tx

`c7 40 00 40`: stock TM_HSCANPacketRunner.sendPacket (fncode TMU1 0x40: cmd = TMU1_CF_TMU_* index, payload = the rest)

#### tmu-aircon-ctrl

cmd `0x03`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_AIRCONCTR; remote climate on: 1 (requestImmediatelyAirCon)); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-aircon-temp-mode

cmd `0x04`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TEMPMD; payload not decoded); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-aircon-temp-set

cmd `0x05`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TEMPSET; payload not decoded (stock converts the setpoint, getConvertTempToSubMicom)); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-defrost-ctrl

cmd `0x06`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_DEFROSTCTR; 1 with the remote climate when defrost is asked); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-charge-ctrl

cmd `0x08`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_CHARGECTR; 1 starts, 0 stops the immediate charge); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-immediate-charge-mode

cmd `0x09`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IMMECHAR_MODE; 1 or 0); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-immediate-charge-soc

cmd `0x0a`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IMMECHAR_DATA; target SOC (convertSoc_CenterToMicom)); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-ig3-relay

cmd `0x0b`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_IG3RLY; payload is the caller's argument); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-ready

cmd `0x0c`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_TMU_RDY); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-charge-cancel

cmd `0x0d`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_CHAR_CANCEL; 0 or 1); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-fail-confirmed

cmd `0x0e`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_FAIL_CONFIRMED); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### tmu-aircon-cancel

cmd `0x0f`, length 1 · 🟡 code

> stock TM_HSCANServiceEV/HEV (MiComDefine TMU1_CF_TMU_AIRCONCTR_CANCEL; sent with 0 before the climate start); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

### usm_tx

`92 11 01 11`: stock USMService sendPacket(0x92, 0x11, func 0x11xx)

#### usm-hud-set-disp-ctrl

cmd `0x02`, length 2 · 🟡 code

> stock USMService (USM_HUD_SET_Disp_Ctrl_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_hud_set_disp_ctrl_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-hud-set-content-selection

cmd `0x03`, length 2 · 🟡 code

> stock USMService (USM_HUD_SET_Content_Selection_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_hud_set_content_selection_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-hud-set-speed-odometer

cmd `0x04`, length 2 · 🟡 code

> stock USMService (USM_HUD_SET_Speed_Odometer_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_hud_set_speed_odometer_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-driver-assi-set-drassi

cmd `0x06`, length 2 · 🟡 code

> stock USMService (USM_Driver_Assi_SET_DrAssi_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_driver_assi_set_drassi_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-driver-assi-set-warn

cmd `0x07`, length 2 · 🟡 code

> stock USMService (USM_Driver_Assi_SET_Warn_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_driver_assi_set_warn_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-driver-assi-set-safety

cmd `0x08`, length 2 · 🟡 code

> stock USMService (USM_Driver_Assi_SET_Safety_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_driver_assi_set_safety_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-drtk-set

cmd `0x09`, length 2 · 🟢 captured

> stock USMService (USM_DrTk_SET_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 1 (door_auto_lock, the menu's Auto Lock) value 2 (enable on speed) then 3 (enable on shift), each answered by USM_DrTk_SET_M_RESP with item 17 and the value at offset 17 (AUTOLOCKIBU), not offset 1; item 2 (door_auto_unlock, Auto Unlock) values 1 (off), 2 (enable at vehicle off) and 3 (enable on shift to P) were answered with item 18 and the value at offset 18 (AUTOUNLOCKIBU); item 6 (door_two_press_unlock, the menu's Two Press Unlock) values 1 (off) and 2 (on) were answered with item 19 and the value at offset 19 (TWOPRESSUNLOCKIBU)

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_drtk_set_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-cluster-set-service

cmd `0x0a`, length 4 · 🟢 captured

> stock USMService (USM_Cluster_SET_Service_C_REQ); micom-tap on an EV6 (2026-12-08): the menu's Service Interval enabled sent 02 00 00 02 and disabled 02 00 00 01, each answered by USM_Cluster_SET_Service_M_RESP with the value at offset 2 (ENABLESERVICEINTERNAL); its Reset sent 05 00 00 01 and got no USM reply; a duration of 1 and of 99 months (the menu's maximum) sent 04 00 00 01 and 04 00 00 63 and got two answers with item 8 each: the second has DURATIONTYPE 0 and the duration in DURATION, the first DURATIONTYPE 1 and other bytes (a distance does the same with DISTANCETYPE; the first looks like a transient state); a distance of 100 sent 03 00 00 64 and got two USM_Cluster_SET_Service_M_RESP with item 4, the first with DISTANCETYPE 1 and the second 0, both distance 100

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| item | byte 0 |  | usm_cluster_set_service_item |
| value | byte 1 | u24 |  |

```mermaid
packet-beta
0-7: "item"
8-31: "value"
```

#### usm-cluster-set-content-vol

cmd `0x0c`, length 2 · 🟢 captured

> stock USMService (USM_Cluster_SET_Content_Vol_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): items 1 (values 1, 2) and 8 (values 0 to 2) got no reply and nothing changed: the micom answered no cluster write; item 9 (theme auto set, the menu's Link to Drive Mode) values 1 and 2 were answered, with the value at offset 10 of USM_Cluster_SET_Content_Vol_M_RESP; item 2 (wiper/lights display, the menu's content selection): value 1 turned it off and was answered with the value at offset 2; 3, 4 and 0 got no reply and changed nothing; 2 was answered but did not turn it on from off; item 4 (icy road warning) values 2 then 1 took the menu from on to off, each answered with the value at offset 4

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_cluster_set_content_vol_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-light-set-lamp

cmd `0x0d`, length 2 · 🟢 captured

> stock USMService (USM_Light_SET_Lamp_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 3 takes 1 and 2 (the usm-lamp-* send entries), 3 gets no reply; the other items not tried

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_light_set_lamp_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-convenience-set-ventilated

cmd `0x0e`, length 2 · 🟡 code

> stock USMService (USM_Convenience_SET_Ventilated_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_convenience_set_ventilated_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-convenience-set-etc

cmd `0x0f`, length 2 · 🟡 code

> stock USMService (USM_Convenience_SET_ETC_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 8 (Recirculate Air on entering tunnels) was toggled in the stock UI, 2 then 1 (1 off), and got no USM_Convenience_SET_ETC_M_RESP; each 1 was followed by a cluster_tx cmd 0x1a frame (00 00 20, 5 zero bytes), seen only then; replaying item 8 from micom-tap got no reply and no 0x1a frame, and the menu did not move: the micom does not apply it, so the setting is the SoC's

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_convenience_set_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-unit-set

cmd `0x11`, length 2 · 🟢 captured

> stock USMService (USM_Unit_SET_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): items 1 and 2 take values 1 and 2 (the usm-unit-* send entries), 0 gets no reply; fuel_efficiency_unit_km (item 3) and fuel_efficiency_unit_mile (item 4) values 1 to 3 got no reply and nothing changed; the other items' values not tried

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_unit_set_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-userprofile-setting

cmd `0x15`, length 2 · 🟡 code

> stock USMService (USM_UserProfile_Setting_C); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_userprofile_setting_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-pwr-folding

cmd `0x1a`, length 2 · 🟡 code

> stock USMService (USM_Pwr_Folding_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_pwr_folding_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-eco-vehicle

cmd `0x1b`, length 2 · 🟡 code

> stock USMService (USM_Eco_Vehicle_C_REQ); not seen from a car. Stock TAppEV3: connector lock mode (item 5) 2 always, 1 while charging, 3 do not lock; smart regeneration (4) toggles 1/2, which is on is unproven; tow weight (0xb) also has a second setter, usm-towmode item 0, and which one the EV6 honours is unknown

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_eco_vehicle_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-rearseat-h

cmd `0x1c`, length 2 · 🟡 code

> stock USMService (USM_RearSeat_H_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_rearseat_h_item |
| value | byte 1 | seat_step |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-healthcare

cmd `0x20`, length 2 · 🟡 code

> stock USMService (USM_HealthCare_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_healthcare_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-smartims20

cmd `0x21`, length 2 · 🟡 code

> stock USMService (USM_SmartIMS20_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_smartims20_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-seat-etc

cmd `0x22`, length 2 · 🟢 captured

> stock USMService (USM_Seat_ETC_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 1 (Eco Mode of the climate control) values 1 then 2, each answered with the value minus 1 at offset 2 of USM_Seat_ETC_M_RESP

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_seat_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-hud-set-etc

cmd `0x23`, length 2 · 🟡 code

> stock USMService (USM_HUD_SET_ETC_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_hud_set_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-clu-set-etc

cmd `0x24`, length 2 · 🟢 captured

> stock USMService (USM_CLU_SET_ETC_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 1 (cluster theme) values 1 to 3 (the menu's Theme A to C) were answered, with the value at offset 2 of USM_CLU_SET_ETC_M_RESP

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_clu_set_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-drtk-set-etc

cmd `0x25`, length 2 · 🟢 captured

> stock USMService (USM_DrTk_SET_ETC_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item door_remote_window (the menu's Remote Window Control) values 1 then 2, each answered by USM_DrTk_SET_ETC_M_RESP with the value at offset 2

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_drtk_set_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-driver-assi-set-etc

cmd `0x26`, length 2 · 🟡 code

> stock USMService (USM_Driver_Assi_SET_ETC_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_driver_assi_set_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-swrc-set

cmd `0x27`, length 2 · 🟡 code

> stock USMService (USM_SWRC_SET_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_swrc_set_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-front-seat-heat-set

cmd `0x28`, length 2 · 🟢 captured

> stock USMService (USM_Front_Seat_Heat_SET_C_REQ); items in the group's enum; sent from micom-tap on an EV6 (2026-12-08, parked): item 0 (driver) and 1 (passenger) with values 6, 7, 8 (heat 1 to 3) and 2 (off) heated the seats and each was answered within 0.6 s by seat-heat-driver or -passenger and USM_Front_Seat_Heat_SET_M_RESP; ventilation values 3 and 4 sent to a driver seat with none got no reply at all (no seat-heat or M_RESP frame), 5 not tried

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_front_seat_heat_set_item |
| value | byte 1 | seat_step |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-all-seat-moving-set

cmd `0x29`, length 2 · 🟡 code

> stock USMService (USM_All_Seat_Moving_SET_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_all_seat_moving_set_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-cms-set

cmd `0x2a`, length 2 · 🟡 code

> stock USMService (USM_CMS_SET_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_cms_set_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-convenience-set-etc-add

cmd `0x2b`, length 2 · 🟢 captured

> stock USMService (USM_Convenience_SET_ETC_ADD_C_REQ); items in the group's enum; micom-tap on an EV6 (2026-12-08): item 0 (rear occupant alert) values 1 then 2, each answered by USM_Convenience_SET_ETC_ADD_M_RESP with the value at offset 1

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_convenience_set_etc_add_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-clu-right-gauge

cmd `0x2c`, length 2 · 🟡 code

> stock USMService (USM_Clu_Right_Gauge_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_clu_right_gauge_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-ergo

cmd `0x2e`, length 2 · 🟡 code

> stock USMService (USM_ERGO_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_ergo_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-seat-2nd-reg-l

cmd `0x2f`, length 2 · 🟡 code

> stock USMService (USM_Seat_2nd_Reg_L_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_seat_2nd_reg_l_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-seat-2nd-reg-r

cmd `0x30`, length 2 · 🟡 code

> stock USMService (USM_Seat_2nd_Reg_R_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_seat_2nd_reg_r_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-eco-vehicle-etc

cmd `0x31`, length 2 · 🟡 code

> stock USMService (USM_Eco_Vehicle_ETC_C_REQ); not seen from a car. Items 0 and 1 (deceleration, link to route) are numbered 1 and 2 in stock's table and readbacks: send what stock sends, confirm by readback

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_eco_vehicle_etc_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-towmode

cmd `0x33`, length 2 · 🟡 code

> stock USMService (USM_TOWMODE_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_towmode_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

#### usm-digitalkey-2nd

cmd `0x34`, length 2 · 🟡 code

> stock USMService (USM_DIGITALKEY_2nd_C_REQ); items in the group's enum; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| item | byte 0 | usm_digitalkey_2nd_item |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "item"
8-15: "value"
```

### body_tx

`c1 44 00 44`: stock BCMService sendPacket(0xc1, 0x44, 0, 0x44, ordinal)

#### body-precrank

cmd `0x07`, length 1 · 🟡 code

> stock BCMService.lockDoor (BODY\$Bcan\$TE_TX_IL ordinal 7, value 1); not seen from a car

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### body-door-unlock

cmd `0x03`, length 1 · 🟢 captured

> stock BCMService.lockDoor(false) (C_CtrlDrUnlockRlyIBOX, ordinal 3): 1 after the precrank and 1 s, 0 after 500 ms; sent with value 1 from micom-tap on an EV6 (2026-12-08, parked): the doors unlocked

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

#### body-door-lock

cmd `0x04`, length 1 · 🟢 captured

> stock BCMService.lockDoor(true) (C_CtrlDrLockRlyIBOX, ordinal 4): 1 after the precrank and 1 s, 0 after 500 ms; an Ioniq 5 app sends this and sees the doors lock (its README); sent with value 1 from micom-tap on an EV6 (2026-12-08, parked): the doors locked

| Field | At |
| --- | --- |
| value | byte 0 |

```mermaid
packet-beta
0-7: "value"
```

### vr_tx

`ca 55 00 55`: stock VRService.sendCommand: sendPacket(0xca, 0x55, 0, 0x55, TE_TX_IL ordinal, [value])

#### vr-wheel-heat

cmd `0x07`, length 1 · 🟡 code

> stock VRService.set_StrgWhlHeated_Cmd_AVN (UNIVRProtocol TE_TX_IL C_StrgWhlHeatedCmdAVN, ordinal 7; its name table assumed to be the ordinals); stock apps send 1 and 0; not seen from a car

| Field | At | Enum |
| --- | --- | --- |
| value | byte 0 | heater_cmd |

```mermaid
packet-beta
0-7: "value"
```

### hev_tx

`88 0c 01 0c`: the poll frame's; HEVService sendPacket(0x88, 0x0c, func)

#### frequent-signal-request

cmd `0x5c`, length 0 · 🟡 code

> stock HEVService.requestFrequentlyChangedSignal: sendPacket(0x88, 0x0c, 0x0c5c), every 1 s from startPeriodicProcess while mIsEV and CAN DB generation > 0; answered by EV power block (0x8c5c)

### cluster_tx

`8f 0d 01 0d`: the ack profile frame; stock ClusterService

#### tbt-turn

cmd `0x04`, length 8 · 🟡 code

> stock ClusterService\$NaviCluster TBTInfo packer (byte 0 straight from the caller); GPM GpmNaviTBTManager.releaseGuidance; nemesis-report worked example "turn right, 0.3 km"

| Field | At | Type | Scale | Enum | Range | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| maneuver | byte 0 |  |  | maneuver |  |  |
| side_street | byte 1 | u16 |  |  |  | invalid 65535 |
| direction | byte 3 |  | 7.5 |  | 0..360 |  |
| distance | byte 4 | u16 |  |  |  | invalid 65535 |
| unit | byte 6 bits 7:4 |  |  | distance_unit |  | invalid 15 |
| side_street_combi | byte 6 bits 3:0 |  |  |  |  |  |
| bar | byte 7 bits 7:4 |  | 10 |  | 0..100 | invalid 15 |
| distance_tenths | byte 7 bits 3:0 |  |  |  | ..9 | invalid 15 |

#### tbt-points

cmd `0x02`, length 9 · 🟡 code

> stock ClusterService\$NaviCluster TBTSubInfo2C packer

| Field | At | Type | Enum | Range | Notes |
| --- | --- | --- | --- | --- | --- |
| p1_unit | byte 0 bits 7:4 |  | distance_unit |  | invalid 15 |
| p1_tenths | byte 0 bits 3:0 |  |  | ..9 | invalid 15 |
| p1_distance | byte 1 | u16 |  |  | invalid 65535 |
| p2_unit | byte 3 bits 7:4 |  | distance_unit |  | invalid 15 |
| p2_tenths | byte 3 bits 3:0 |  |  | ..9 | invalid 15 |
| p2_distance | byte 4 | u16 |  |  | invalid 65535 |
| p3_unit | byte 6 bits 7:4 |  | distance_unit |  | invalid 15 |
| p3_tenths | byte 6 bits 3:0 |  |  | ..9 | invalid 15 |
| p3_distance | byte 7 | u16 |  |  | invalid 65535 |

#### cluster-sub-info

cmd `0x03`, length 9 · 🟡 code

> stock ClusterService\$NaviCluster TBTSubInfo packer; the captured ack frame

| Field | At | Type | Scale | Enum | Range | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| remaining_unit | byte 0 bits 7:4 |  |  | distance_unit |  | invalid 15 |
| remaining_tenths | byte 0 bits 3:0 |  |  |  | ..9 | invalid 15 |
| eta_hour | byte 1 |  |  |  | ..23 | invalid 255 |
| eta_minute | byte 2 |  |  |  | ..59 | invalid 255 |
| compass | byte 3 |  | 7.5 |  | 0..360 | invalid 63 |
| time_type | byte 4 |  |  |  |  |  |
| remaining | byte 5 | u16 |  |  |  | invalid 65535 |
| time_format | byte 7 |  |  |  |  |  |
| est_point_type | byte 8 |  |  |  |  | invalid 255 |

#### nav-operation

cmd `0x11`, length 1 · 🟡 code

> stock ClusterService\$NaviCluster.sendOperationStatus (1 byte), Navigation\$Func OPERATION_STATUS 0x11; GPM claimCluster/onStatus; DiPO u.java claim and release

| Field | At | Enum |
| --- | --- | --- |
| status | byte 0 | operation |

```mermaid
packet-beta
0-7: "status"
```

#### tbt-alive

cmd `0x0e`, length 1 · 🟡 code

> stock ClusterService\$NaviCluster.sendAlive (mIsAlive 1/0), Navigation\$Func ALIVE 0x0e

| Field | At | Type |
| --- | --- | --- |
| alive | byte 0 | bool |

```mermaid
packet-beta
0-7: "alive"
```

#### cluster-day-night

cmd `0x0f`, length 1 · 🟡 code

> stock ClusterService\$NaviCluster.sendDayNight (mIsNight 1/0), Navigation\$Func DAY_NIGHT_STATUS 0x0f

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | day_night |

```mermaid
packet-beta
0-7: "mode"
```

### status_tx

`c3 4d 00 4d`

#### cluster-position

cmd `0x17`, length 8 · 🟡 code

> stock ClusterLocationManager.sendLocationInfo / ClusterService.updatePositionInfo (IL HU_CurPosition), every 1 s with IGN on; the captured frames decode to the unit's position then

| Field | At | Type | Scale | Offset | Range |
| --- | --- | --- | --- | --- | --- |
| lat_arcsec | byte 0 | u32 | 0.01 | -1.34217727e+06 | -324000..324000 |
| lon_arcsec | byte 4 | u32 | 0.01 | -1.34217727e+06 | -648000..648000 |

```mermaid
packet-beta
0-31: "lat_arcsec"
32-63: "lon_arcsec"
```

### poll_tx

`88 0c 01 0c`

#### batt-cond-route-distance

cmd `0x66`, length 2 · 🟢 captured

> stock HEVService.setBattCondRouteDis: sendPacket(0x88, 0x0c, 0x0c66, [hi, lo]); seen on an EV6 (2026-12-09) as 2047 when the EV setting was enabled

| Field | At | Type | Range |
| --- | --- | --- | --- |
| km | byte 0 | u16 | ..2047 |

```mermaid
packet-beta
0-15: "km"
```

#### batt-cond-remain-time

cmd `0x65`, length 2 · 🟢 captured

> stock HEVService.setBattCondRemainTime: sendPacket(0x88, 0x0c, 0x0c65, [hi, lo]); seen on an EV6 (2026-12-09) as 1023 when the EV setting was enabled

| Field | At | Type | Range |
| --- | --- | --- | --- |
| minutes | byte 0 | u16 | ..1023 |

```mermaid
packet-beta
0-15: "minutes"
```

#### batt-cond-ev-station

cmd `0x68`, length 2 · 🟢 captured

> stock HEVService.setBattCondEvStation: sendPacket(0x88, 0x0c, 0x0c68, [flag & 0xf, type & 0xf]), then HEVService\$6 [7, 7] after 120 ms; seen on an EV6 (2026-12-09), 0/0 then 7/7, when the EV setting was enabled; github.com/paytondevs/gen5w-preconditioning PreconditioningProfile

| Field | At | Range |
| --- | --- | --- |
| flag | byte 0 | ..15 |
| type | byte 1 | ..15 |

```mermaid
packet-beta
0-7: "flag"
8-15: "type"
```

#### batt-cond-mode

cmd `0x62`, length 1 · 🟢 captured

> stock HEVManager.setBatteryConditioning -> HEVService: sendPacket(0x88, 0x0c, 0x0c62, [mode]), then HEVService\$5 [0] after 120 ms; seen on an EV6 (2026-12-09): enabling the EV setting sent on, then the stop route (2047 km, 1023 min), default, and station 0/0, 7/7

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | batt_cond_mode |

```mermaid
packet-beta
0-7: "mode"
```

#### ev-off-peak

cmd `0x05`, length 5 · 🟡 code

> stock HEVService.setEconomicChargeTime, mCanDBGenerationInfo >= 2: sendPacket(0x88, 0x0c, 0x0c05, 5 bytes)

| Field | At | Enum | Range |
| --- | --- | --- | --- |
| start_hour | byte 0 bits 7:3 |  | ..23 |
| start_min_bits | byte 0 bits 2:0 |  |  |
| end_hour | byte 1 bits 7:3 |  | ..23 |
| end_min_bits | byte 1 bits 2:0 |  |  |
| weekend_start_hour_low | byte 2 bits 7:5 |  |  |
| weekend_start_min_bits | byte 2 bits 2:0 |  |  |
| weekend_end_hour_low | byte 3 bits 7:5 |  |  |
| weekend_end_min_bits | byte 3 bits 2:0 |  |  |
| mode | byte 4 bits 7:6 | sched_charge_mode |  |

#### ev-departures

cmd `0x06`, length 7 · 🟡 code

> stock HEVService.setDepartTimeNClimateSet, mCanDBGenerationInfo >= 2: sendPacket(0x88, 0x0c, 0x0c06, 7 bytes); readback G3CAN_VCU_04_1/2/3_M

| Field | At | Range | Notes |
| --- | --- | --- | --- |
| d1_hour | byte 0 bits 7:3 | ..23 |  |
| d1_min_bits | byte 0 bits 2:0 |  |  |
| d1_mon | byte 1 bits 7 |  |  |
| d1_tue | byte 1 bits 6 |  |  |
| d1_wed | byte 1 bits 5 |  |  |
| d1_thu | byte 1 bits 4 |  |  |
| d1_fri | byte 1 bits 3 |  |  |
| d1_sat | byte 1 bits 2 |  |  |
| d1_sun | byte 1 bits 1 |  |  |
| d1_on | byte 1 bits 0 |  |  |
| d2_hour | byte 2 bits 7:3 | ..23 |  |
| d2_min_bits | byte 2 bits 2:0 |  |  |
| d2_mon | byte 3 bits 7 |  |  |
| d2_tue | byte 3 bits 6 |  |  |
| d2_wed | byte 3 bits 5 |  |  |
| d2_thu | byte 3 bits 4 |  |  |
| d2_fri | byte 3 bits 3 |  |  |
| d2_sat | byte 3 bits 2 |  |  |
| d2_sun | byte 3 bits 1 |  |  |
| d2_on | byte 3 bits 0 |  |  |
| d1_climate | byte 4 bits 7 |  |  |
| d1_temp | byte 4 bits 6:1 |  |  |
| d1_temp_unit | byte 4 bits 0 |  |  |
| d1_defrost | byte 5 bits 7 |  |  |
| d2_climate | byte 5 bits 6 |  |  |
| d2_temp | byte 5 bits 5:0 |  | from "Scheduled climate temperature" |
| d2_temp_unit | byte 6 bits 7 |  | from "Temperature unit" |
| d2_defrost | byte 6 bits 6 |  |  |

#### ev-charge-limits

cmd `0x18`, length 7 · 🟢 captured

> stock HEVService.setTargetSOCext, mCanDBGenerationInfo >= 2: sendPacket(0x88, 0x0c, 0x0c18, 7 bytes), from TAppEV3 one limit per frame; readback items 0x21/0x22/0x44; stock under QEMU (micom-fake, 2026-11-12) sends exactly these frames; on an EV6 (2026-12-09) the stock UI sent them: DC 80, 90 and 100 %, then AC 50 and 100 %, each alone with the other fields invalid

| Field | At | Scale | Unit | Range | Notes |
| --- | --- | --- | --- | --- | --- |
| winter_mode | byte 2 bits 7:6 |  |  |  | invalid 3 |
| ac_limit | byte 4 | 0.5 | % | 50..100 | invalid 255 |
| dc_limit | byte 5 | 0.5 | % | 50..100 | invalid 255 |
| route_limit | byte 6 | 0.5 | % |  | invalid 255 |

#### ev-charging-current

cmd `0x5b`, length 1 · 🟡 code

> stock HEVService.setOBCCurrent (flag 82 = 1): sendPacket(0x88, 0x0c, 0x0c5b, getInCurrModeValue(iccb, false)), 0 after 120 ms; stock under QEMU (micom-fake, 2026-11-12) sends exactly these frames, not seen from a car; the EV6 sent 0x5e instead (ev-charging-current-ready)

| Field | At | Enum |
| --- | --- | --- |
| current | byte 0 | ac_current |

```mermaid
packet-beta
0-7: "current"
```

#### ev-charging-current-ready

cmd `0x5e`, length 1 · 🟢 captured

> micom-tap on an EV6 (2026-12-09): the stock UI sent 60, 90 and 100 % as 03, 02 and 01, each followed by 00 about 0.1 s later; read back by VCMS_CHGINCURRMODSTA with the same code

| Field | At | Enum |
| --- | --- | --- |
| current | byte 0 | ac_current |

```mermaid
packet-beta
0-7: "current"
```

#### ev-v2l-limit

cmd `0x5a`, length 1 · 🟡 code

> stock HEVService: sendPacket(0x88, 0x0c, 0x0c5a, limSoc), 0xff after 120 ms

| Field | At | Notes |
| --- | --- | --- |
| limit | byte 0 | invalid 255 |

```mermaid
packet-beta
0-7: "limit"
```

#### ev-utility-mode

cmd `0x5d`, length 1 · 🟢 captured

> stock HEVService.setUtilModeSet (V015, deodexed -a 18): sendPacket(0x88, 0x0c, 0x0c5d, mode), 0 after 120 ms; TAppEV3 sends 2 (on) only; read back as item 0x58, refused as item 0x59 = 2; seen from an EV6 (2026-12-09): 2, then 0 0.8 s later, read back as item 0x58 = 2 at that moment

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | utility_mode |

```mermaid
packet-beta
0-7: "mode"
```

### system_tx

`8a 01 01 01`: the CPU-alive reply

#### hu-day-night

cmd `0x90`, length 1 · 🟡 code

> stock SystemService.sendHUDayNightState (sendPacket 0x8a, 1, func 0x0190); micom firmware dispatcher 0x774a2 case 0x90 -> FUN_000d4a3a; stock under QEMU (micom-fake, 2026-11-12): 01 day, 02 night

| Field | At | Range |
| --- | --- | --- |
| state | byte 0 | ..3 |

```mermaid
packet-beta
0-7: "state"
```

#### hu-theme

cmd `0x8f`, length 1 · 🟡 code

> stock SystemService.sendGuiThemeType (sendPacket 0x8a, 1, func 0x018f) from VideoSetupService.sendThemeType (USE_ECOGUI_COMMON: uiMode night 4, else 3); micom firmware dispatcher 0x774a2 case 0x8f -> FUN_000d6568; stock under QEMU (micom-fake, 2026-11-12): 04 at micom ready, 03 and 04 as the UI mode went day and night

| Field | At | Enum |
| --- | --- | --- |
| theme | byte 0 | gui_theme |

```mermaid
packet-beta
0-7: "theme"
```

#### sys-update-reservation

cmd `0x57`, length 2 · 🟠 inferred

> micom dispatcher cmd 0x57 -> event 0x125; emulated firmware console 2026-11-10 ('SYS_UPDATE_RESERVATION_C : 0x1, 0x20'); stock SystemService.setUpdateReservation sends [on, hours 0..12]

| Field | At |
| --- | --- |
| on | byte 0 |
| hours | byte 1 |

```mermaid
packet-beta
0-7: "on"
8-15: "hours"
```

#### sys-download-reservation

cmd `0x8d`, length 2 · 🟠 inferred

> micom dispatcher cmd 0x8d -> event 0x18a; emulated firmware console 2026-11-10 ('SYS_DOWNLOAD_RESERVATION_C : 0x1, 0xFA'); stock setDownloadReservation sends [on, time], and setDownloadReservationWithMinute [on, hour, min] (3 bytes: not modelled, a to_micom message has one length)

| Field | At |
| --- | --- |
| on | byte 0 |
| time | byte 1 |

```mermaid
packet-beta
0-7: "on"
8-15: "time"
```

#### svm-mode

cmd `0xfa`, length 1 · 🟠 inferred

> stock HKMC_EngineerMode camera.SVM (V015.011): IMicomDataService.sendMicomData(0x8a, 1, 1, 1, 0xfa, [mode]) from the svm_mode list

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | svm_mode |

```mermaid
packet-beta
0-7: "mode"
```

#### svm-mode-request

cmd `0xfb`, length 1 · 🟠 inferred

> stock HKMC_EngineerMode camera.SVM.onCreate: sendMicomData(0x8a, 1, 1, 1, 0xfb, [0]) right after registering its callback

| Field | At |
| --- | --- |
| query | byte 0 |

```mermaid
packet-beta
0-7: "query"
```

#### vehicle-interface-on

cmd `0x3c`, length 1 · 🟠 inferred

> stock HKMC_EngineerMode dealermode.VehicleInterface (V015.011): SystemService.setVehicleInterfaceOnOff -> sendPacket(0x8a, 1, 0x013c, [onoff]); reply func 0x813d to onVehicleInterfaceStatus

| Field | At | Enum |
| --- | --- | --- |
| enable | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "enable"
```

#### cpu-variant-save

cmd `0x94`, length 4 · 🟠 inferred

> stock HKMC_EngineerMode EM_VariantCpuFirst.nv -> EngineeringMode.saveCpuVariantCodeToMicom -> SystemService: sendPacket(0x8a, 1, 0x194, [VE, VF, VG, VI]) (V015.011); VI is setVariantVMemo's value

| Field | At |
| --- | --- |
| mtc_atc | byte 0 |
| bt_name | byte 1 |
| doors | byte 2 |
| voice_memo | byte 3 |

```mermaid
packet-beta
0-7: "mtc_atc"
8-15: "bt_name"
16-23: "doors"
24-31: "voice_memo"
```

#### sys-sleep-boot-control

cmd `0x67`, length 2 · 🟠 inferred

> micom dispatcher cmd 0x67; name tentative (strings in the event consumers). Stock's only sender is the micom serial-log switch (intent seriallog.enable, and at micom ready if persist.sys.seriallog): [00, on]

| Field | At |
| --- | --- |
| mode | byte 0 |
| flag | byte 1 |

```mermaid
packet-beta
0-7: "mode"
8-15: "flag"
```

### tuner_tx

`87 03 01 03`: micom-tap strace on an EV6, 2026-12-08, 224 frames; stock RadioService.sendSetSubFrequencyCommand (func 0x0304)

#### radio-sub-tune

cmd `0x04`, length 3 · 🟢 captured

> micom-tap strace on an EV6, 2026-12-08 (224 frames, 12 frequencies, 87.5-105.9 MHz); stock RadioService.sendSetSubFrequencyCommand (baksmali): payload [freq >> 8, freq & 0xff, 1], sndId 0x87, rcvId 3, type 1, func 0x0304

| Field | At | Type | Enum |
| --- | --- | --- | --- |
| frequency | byte 0 | u16 |  |
| tuner | byte 2 |  | sub_tuner |

```mermaid
packet-beta
0-15: "frequency"
16-23: "tuner"
```

### display_tx

`8c 08 01 08`: EV6 micom firmware V002.208, firmware emulation

#### backlight

cmd `0x02`, length 1 · 🟡 code

> firmware emulation: ff 8c 08 01 08 02 00 02 01 73 on, ... 00 72 off; eMIOS0 ch 6 PWM

| Field | At | Type |
| --- | --- | --- |
| on | byte 0 bits 0 | bool |

### system_tx

`8a 01 01 01`: the CPU-alive reply

#### shutdown-ack

cmd `0x09`, length 1 · 🟡 code

> firmware emulation: 0x0109 [01] ff 8a 01 01 01 09 00 02 01 7e, [02] ... 02 7d; status bits b8, b12

| Field | At | Enum |
| --- | --- | --- |
| stage | byte 0 | shutdown_ack |

```mermaid
packet-beta
0-7: "stage"
```

### display_tx

`8c 08 01 08`: EV6 micom firmware V002.208, firmware emulation

#### backlight-dim-mode

cmd `0x01`, length 1 · 🟡 code

> stock MON_SET_DIMMING_MODE_C (0 auto, 1 daylight, 2 night, 3 manual); micom firmware 0x0801 handler; EEPROM trace under emulation

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | dim_mode |

```mermaid
packet-beta
0-7: "mode"
```

#### backlight-period-level

cmd `0x07`, length 2 · 🟡 code

> stock dimming brightness [period, level]; micom firmware 0x0807 handler; EEPROM trace under emulation

| Field | At | Enum | Range |
| --- | --- | --- | --- |
| period | byte 0 | period |  |
| level | byte 1 |  | ..10 |

```mermaid
packet-beta
0-7: "period"
8-15: "level"
```

#### backlight-manual-level

cmd `0x1a`, length 2 · 🟢 captured

> stock user brightness; micom firmware 0x081A handler; EEPROM trace under emulation; the stock slider and button on an EV6 (2026-12-08) sent 10 to 1000 in steps of 10: the menu's brightness is this divided by 10 (10 shows as 1), a button press one step

| Field | At | Type | Range |
| --- | --- | --- | --- |
| level | byte 0 | u16 | 10..1000 |

```mermaid
packet-beta
0-15: "level"
```

#### backlight-auto-adjust

cmd `0x18`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08), replayed from micom-tap with the same micom replies; the menu did not follow the replay

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | auto_adjust |

```mermaid
packet-beta
0-7: "mode"
```

### status_tx

`c3 4d 00 4d`

#### cluster-blue-light-filter

cmd `0x18`, length 2 · 🟢 captured

> stock UI on an EV6 (2026-12-08): toggled on and off, and the warmth set to 1 and 9; replayed from micom-tap at levels 1, 9 and 5 and off, the cluster colour followed

| Field | At | Enum | Range |
| --- | --- | --- | --- |
| level | byte 0 |  | 1..9 |
| state | byte 1 | setting_off_on |  |

```mermaid
packet-beta
0-7: "level"
8-15: "state"
```

### clock_tx

`c2 43 00 43`

#### climate-ac-auto-dry

cmd `0x23`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): 1 then 2, each answered by DATC_AfterBlowUSMSta carrying the value

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "state"
```

#### climate-auto-defog

cmd `0x03`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): 0, 1, 0, 1, ending on; the answers were 1, 0, 1, 0

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

#### climate-defog-defrost

cmd `0x1e`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): off, then on (the end state), twice, each answered by CF_Datc_DefLogic_USM_State carrying the value

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "state"
```

#### climate-smart-ventilation

cmd `0x04`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): off, then on, each answered by the decoded reply

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

#### climate-auto-dehumidify

cmd `0x1d`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): off, then on, each answered by the decoded reply

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "state"
```

#### climate-recirculate-on-washer

cmd `0x1f`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): toggled on and off, ending on, each answered by DATC_WshFldUSMSta carrying the value

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "state"
```

### audio_tx

`85 02 01 02`: stock micomd strace, source switch

#### main-volume

cmd `0x03`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): a sweep 0 to 45 and back gave the 46 raw values of the main_volume enum, one frame per step, bit 7 clear; Quiet Mode on sent 0x99 (level 5) from level 34 and 0x92 (level 3, unchanged) from level 3, off sent 0xbe (level 34), all with bit 7

| Field | At | Enum |
| --- | --- | --- |
| level | byte 0 bits 6:0 | main_volume |
| store | byte 0 bits 7 | volume_store |

### body_tx

`c1 44 00 44`: stock BCMService sendPacket(0xc1, 0x44, 0, 0x44, ordinal)

#### charge-door

cmd `0x18`, length 1 · 🟢 captured

> service call com.hkmc.micom.bcm 84 on an EV6 in P (2026-12-09): i32 0 sent 1 and the door opened, charge-port 1 after 0.6 s; i32 1 sent 2 and it closed, charge-port 2 after 2 s

| Field | At | Enum |
| --- | --- | --- |
| action | byte 0 | charge_door |

```mermaid
packet-beta
0-7: "action"
```

### vr_tx

`ca 55 00 55`: stock VRService.sendCommand: sendPacket(0xca, 0x55, 0, 0x55, TE_TX_IL ordinal, [value])

#### window-driver

cmd `0x01`, length 1 · 🟢 captured

> micom-tap on an EV6, parked (2026-12-09): 1 and 2 a short step down and up, 5 all the way down, 6 all the way up; window-driver-switch reported each value and window-driver-position followed

| Field | At | Enum |
| --- | --- | --- |
| action | byte 0 | window_cmd |

```mermaid
packet-beta
0-7: "action"
```

#### window-passenger

cmd `0x02`, length 1 · 🟢 captured

> micom-tap on an EV6, parked (2026-12-09): 1 and 2 a short step down and up, 5 all the way down, 6 all the way up; window-passenger-switch reported each value and window-passenger-position followed

| Field | At | Enum |
| --- | --- | --- |
| action | byte 0 | window_cmd |

```mermaid
packet-beta
0-7: "action"
```

### clock_tx

`c2 43 00 43`

#### climate-driver-temp-step

cmd `0x30`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): up and down, twice; climate-driver-set followed by one step (and climate-passenger-set too while the zones were synced)

| Field | At | Enum |
| --- | --- | --- |
| step | byte 0 | climate_step |

```mermaid
packet-beta
0-7: "step"
```

#### climate-passenger-temp-step

cmd `0x2f`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): up then down; climate-passenger-set followed by one step

| Field | At | Enum |
| --- | --- | --- |
| step | byte 0 | climate_step |

```mermaid
packet-beta
0-7: "step"
```

#### climate-fan-step

cmd `0x2e`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): up from level 1 to 8 and down to 5; climate-fan followed by one level each time

| Field | At | Enum |
| --- | --- | --- |
| step | byte 0 | climate_step |

```mermaid
packet-beta
0-7: "step"
```

#### climate-fan-set

cmd `0x13`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): raw 2 to 9 up, down and out of order; climate-fan answered each with the same raw value, and the first one turned climate-auto off

| Field | At | Offset | Range |
| --- | --- | --- | --- |
| level | byte 0 | -1 | 1..8 |

```mermaid
packet-beta
0-7: "level"
```

#### climate-airflow-set

cmd `0x14`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 4, 1, 2, 3; climate-airflow answered each with the same value, and the first turned climate-auto off

| Field | At | Enum |
| --- | --- | --- |
| mode | byte 0 | climate_airflow_set |

```mermaid
packet-beta
0-7: "mode"
```

#### climate-auto-press

cmd `0x15`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): six presses, each answered by climate-auto-level and climate-auto-level-inverse, and climate-auto 1 and the fan to auto (0x0a) when auto had been off

| Field | At | Enum |
| --- | --- | --- |
| press | byte 0 | press |

```mermaid
packet-beta
0-7: "press"
```

#### climate-ac-set

cmd `0x16`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 0 then 1; climate-ac answered each with the same value

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

#### climate-zones-set

cmd `0x29`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 1 then 2; climate-zones answered 0 (independent) then 1 (synced)

| Field | At | Enum |
| --- | --- | --- |
| zones | byte 0 | climate_zones_set |

```mermaid
packet-beta
0-7: "zones"
```

#### climate-driver-only-set

cmd `0x2a`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 1 then 0; climate-driver-only answered each with the same value, and climate-passenger-set went to 0 while on

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

#### climate-heat-set

cmd `0x2b`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 1 then 0; climate-heat answered each with the same value, and 1 turned climate-auto off

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

#### climate-screen

cmd `0x32`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-09): 1 on opening the climate screen, 0 on closing it, three times; no reply

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | climate_screen |

```mermaid
packet-beta
0-7: "state"
```

### camera_tx

`c4 01 01 01`: micom-tap strace on an EV6, 2026-12-08: the camera menu's Extended Rear View Monitor

#### extended-rear-view-monitor

cmd `0x71`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): off, then on (the end state)

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | off_on_bit |

```mermaid
packet-beta
0-7: "state"
```

### camera_node_tx

`c4 50 00 50`: micom-tap strace on an EV6, 2026-12-08: the camera menu's Rear View Parking Guide Lines; camera_node's (gear_node's) reverse

#### rear-view-guide-lines

cmd `0x1b`, length 1 · 🟢 captured

> stock UI on an EV6 (2026-12-08): off, then on (the end state)

| Field | At | Enum |
| --- | --- | --- |
| state | byte 0 | setting_off_on |

```mermaid
packet-beta
0-7: "state"
```

### tele_tx

`8e 0b 01 0b`: stock BCMService CAN validity requests (sendPacket(0x8e, 0x0b, func 0x0bxx))

#### tele-communication-start

cmd `0xc0`, length 1 · 🟡 code

> stock TM_HSCANPacketRunner.sendCommunicationStartFrame (com.infobank, TAppService): [c0] every 500 ms until an answer with cmd 0xc0 comes back on the hscan_mux socket, which hscand fills from SPI, not from this link

| Field | At | Range |
| --- | --- | --- |
| echo | byte 0 | 192..192 |

```mermaid
packet-beta
0-7: "echo"
```

#### bcan-validity-request

cmd `0xc7`, length 1 · 🟡 code

> stock BCMService.isBcanValid: sendPacket(0x8e, 0x0b, 1, 0x0b, 0xc7, [c7]) at micom ready, then every 1 s until B-CAN validity reports byte 1 = 1 (as send: bcan-valid-request)

| Field | At | Range |
| --- | --- | --- |
| echo | byte 0 | 199..199 |

```mermaid
packet-beta
0-7: "echo"
```

### clock_tx

`c2 43 00 43`

#### datc-clock

cmd `0x33`, length 11 · 🟡 code

> stock DATCService.sendTimer: HU_DATC_CLOCK_C_REQ (TE_TX_IL ordinal 51), every 1 s from micom ready; getClockCanData fills the calendar only once real time is set, else 0 or the source, 3, ff ff ff 0f 3 ff ff 3 and the source again (seen in emulation as 00 03 ff ff ff 0f 03 ff ff 03 00)

| Field | At | Enum | Range | Notes |
| --- | --- | --- | --- | --- |
| time_source | byte 0 | datc_time_source |  |  |
| time_format | byte 1 | datc_time_format |  |  |
| hour | byte 2 |  | ..23 | invalid 255 |
| minute | byte 3 |  | ..59 | invalid 255 |
| second | byte 4 |  | ..59 | invalid 255 |
| month | byte 5 |  | 1..12 | invalid 15 |
| century | byte 6 | datc_century |  |  |
| year | byte 7 |  | ..99 | invalid 255 |
| day | byte 8 |  | 1..31 | invalid 255 |
| am_pm | byte 9 | datc_am_pm |  |  |
| time_source_repeat | byte 10 | datc_time_source |  |  |

```mermaid
packet-beta
0-7: "time_source"
8-15: "time_format"
16-23: "hour"
24-31: "minute"
32-39: "second"
40-47: "month"
48-55: "century"
56-63: "year"
64-71: "day"
72-79: "am_pm"
80-87: "time_source_repeat"
```

### rspa_tx

`94 13 01 13`: stock PgsService.requestRspaInfo / requestRspaControl

#### rspa-info-request

cmd `0x02`, length 1 · 🟡 code

> stock PgsService.requestRspaInfo: RSPA_INFO_C_REQ sendPacket(0x94, 0x1302, [info]), a binder call from HKMC_RearCamera; answered by RSPA info

| Field | At | Enum |
| --- | --- | --- |
| info | byte 0 | rspa_info |

```mermaid
packet-beta
0-7: "info"
```

#### rspa-control

cmd `0x01`, length 2 · 🟡 code

> stock PgsService.requestRspaControl: RSPA_CTRL_C_REQ sendPacket(0x94, 0x1301, [control, value]); cameraHandover, requestHandover and the remote engine status send disp_rdy 1 (display possible); disp_rdy values 0 impossible, 1 possible, 3 invalid

| Field | At | Enum |
| --- | --- | --- |
| control | byte 0 | rspa_control |
| value | byte 1 |  |

```mermaid
packet-beta
0-7: "control"
8-15: "value"
```

## Signals

| Name | Header | Cmd | Kind | Label | State | Status | Ref |
| --- | --- | --- | --- | --- | --- | --- | --- |
| climate-burst | `43 c2 00 c3` (climate_panel) | 0x1b | burst lines |  |  |  |  |
| climate-driver-set-c | `43 c2 00 c3` (climate_panel) | 0x05 | number values | Climate driver set point | driver_set_half_c |  | DATCService DrTempDispC / PsTempDispC (C = raw * 0.5 + 14; 1 LO, 254 HI); DATC_DrTempDispC: stock UNIDatcProtocol TE_RX_IL ordinal 5 (func 0xc305); the DE_22_E firmware sends it in emulation when CAN 0x131 byte 0 bits 0..7 changes; same source in TM_PE_H, SK3_22_E |
| climate-driver-set | `43 c2 00 c3` (climate_panel) | 0x07 | number values | Climate driver set point | driver_set_f |  | DATC_DrTempDispF: stock UNIDatcProtocol TE_RX_IL ordinal 7 (func 0xc307); the DE_22_E firmware sends it in emulation when CAN 0x131 byte 2 bits 0..7 changes; same source in TM_PE_H, SK3_22_E |
| climate-passenger-set-c | `43 c2 00 c3` (climate_panel) | 0x09 | number values | Climate passenger set point | passenger_set_half_c |  | DATC_PsTempDispC: stock UNIDatcProtocol TE_RX_IL ordinal 9 (func 0xc309); the TM_PE_H firmware sends it in emulation when CAN 0x131 byte 4 bits 0..7 changes |
| climate-passenger-set | `43 c2 00 c3` (climate_panel) | 0x0b | number values | Climate passenger set point | passenger_set_f |  | DATC_PsTempDispF: stock UNIDatcProtocol TE_RX_IL ordinal 11 (func 0xc30b); the TM_PE_H firmware sends it in emulation when CAN 0x131 byte 6 bits 0..7 changes |
| climate-airflow | `43 c2 00 c3` (climate_panel) | 0x0d | enum | Climate airflow | airflow |  | DATC_ModeDisp: stock UNIDatcProtocol TE_RX_IL ordinal 13 (func 0xc30d); the DE_22_E firmware sends it in emulation when CAN 0x132 byte 0 bits 0..3 changes; same source in TM_PE_H, SK3_22_E |
| climate-auto | `43 c2 00 c3` (climate_panel) | 0x0f | flag | Climate auto | auto |  | DATC_AutoDisp: stock UNIDatcProtocol TE_RX_IL ordinal 15 (func 0xc30f); the DE_22_E firmware sends it in emulation when CAN 0x132 byte 1 bits 0..1 changes; same source in TM_PE_H, SK3_22_E |
| climate-ac | `43 c2 00 c3` (climate_panel) | 0x11 | flag | Climate A/C | ac |  | DATC_AcDisp: stock UNIDatcProtocol TE_RX_IL ordinal 17 (func 0xc311); the DE_22_E firmware sends it in emulation when CAN 0x132 byte 2 bits 0..1 changes; same source in TM_PE_H, SK3_22_E |
| climate-fan | `43 c2 00 c3` (climate_panel) | 0x15 | fan | Climate fan | fan |  | DATC_MainBlowerDisp: stock UNIDatcProtocol TE_RX_IL ordinal 21 (func 0xc315); the EV6 firmware sends it in emulation when CAN 0x384 byte 3 bits 0..3 changes; other builds: DE_22_E CAN 0x132 byte 7 bits 0..3; TM_PE_H CAN 0x132 byte 7 bits 0..3; SK3_22_E CAN 0x132 byte 7 bits 0..3 |
| climate-driver-only | `43 c2 00 c3` (climate_panel) | 0x19 | flag | Climate driver only | driver_only |  |  |
| climate-recirculation | `43 c2 00 c3` (climate_panel) | 0x1e, 0x43 | flag | Climate recirculation | recirculation |  |  |
| climate-zones | `43 c2 00 c3` (climate_panel) | 0x27 | flag | Climate zones | zones_synced |  | DATC_SyncDisp: stock UNIDatcProtocol TE_RX_IL ordinal 39 (func 0xc327); the TM_PE_H firmware sends it in emulation when CAN 0x134 byte 3 bits 0..3 changes |
| climate-heat | `43 c2 00 c3` (climate_panel) | 0x33 | flag | Climate heat |  |  | DATC_HeatDisp: stock UNIDatcProtocol TE_RX_IL ordinal 51 (func 0xc333); the EV6 firmware sends it in emulation when CAN 0x384 byte 4 bits 0..1 changes |
| climate-on | `43 c2 00 c3` (climate_panel) | 0x12 | flag | Climate | on |  | stock DATCService DATC_OpSts; 00 and 01 seen; DATC_OpSts: stock UNIDatcProtocol TE_RX_IL ordinal 18 (func 0xc312); the EV6 firmware sends it in emulation when CAN 0x383 byte 4 bits 0..2 changes; same source in NE1_E (Ioniq 5) |
| climate-key | `43 c2 00 c3` (climate_panel) | 0x16 | flag | Climate key |  | 🟡 code | stock DATCService DATC_ClimateScnDisp -> the climate screen |
| climate-auto-level | `43 c2 00 c3` (climate_panel) | 0x4f | number values | Climate auto level |  |  | DATC_MltAutoBlrTxt: stock UNIDatcProtocol TE_RX_IL ordinal 79 (func 0xc34f); the EV6 firmware sends it in emulation when CAN 0x42A byte 3 bits 0..2 changes; same source in NE1_E (Ioniq 5) |
| climate-auto-level-inverse | `43 c2 00 c3` (climate_panel) | 0x50 | number values | Climate auto level (inverse) |  |  | DATC_AutoStep: stock UNIDatcProtocol TE_RX_IL ordinal 80 (func 0xc350); the EV6 firmware sends it in emulation when CAN 0x384 byte 7 bits 0..3 changes; same source in NE1_E (Ioniq 5) |
| seat-heat-driver | `55 ca 00 d5` (seat_node) | 0x20 | number values | Seat heat, driver | driver_seat_heat |  |  |
| seat-heat-passenger | `55 ca 00 d5` (seat_node) | 0x21 | number values | Seat heat, passenger | passenger_seat_heat |  |  |
| seat-heat-driver-repeat | `44 c1 00 c4` (body) | 0x19 | number values | Seat heat, driver (repeat) | driver_seat_heat |  |  |
| seat-heat-passenger-repeat | `44 c1 00 c4` (body) | 0x1b | number values | Seat heat, passenger (repeat) | passenger_seat_heat |  |  |
| seat-heat-rear-left | `44 c1 00 c4` (body) | 0x1d | number values | Seat heat, rear left |  | 🟡 code | stock BODY C_RLSeatHeatState |
| seat-heat-rear-right | `44 c1 00 c4` (body) | 0x1f | number values | Seat heat, rear right |  | 🟡 code | stock BODY C_RRSeatHeatState |
| steering-wheel-heat | `44 c1 00 c4` (body) | 0x0d | number | Steering wheel heat |  | 🟡 code | stock BODY C_StrgWhlHeatedState |
| rear-defrost | `44 c1 00 c4` (body) | 0x0e | flag | Rear defrost | rear_defrost | 🟡 code | stock BODY C_DefoggerRly |
| window-driver-switch | `55 ca 00 d5` (seat_node) | 0x08 | enum | Window driver |  |  |  |
| window-passenger-switch | `55 ca 00 d5` (seat_node) | 0x0b | enum | Window passenger |  |  |  |
| window-driver-position | `55 ca 00 d5` (seat_node) | 0x06 | enum | Window driver |  |  |  |
| window-passenger-position | `55 ca 00 d5` (seat_node) | 0x09 | enum | Window passenger |  |  |  |
| window-driver-switch-repeat | `44 c1 00 c4` (body) | 0x26 | enum | Window driver |  |  |  |
| window-passenger-switch-repeat | `44 c1 00 c4` (body) | 0x27 | enum | Window passenger |  |  |  |
| window-driver-position-repeat | `44 c1 00 c4` (body) | 0x24 | enum | Window driver |  |  |  |
| window-passenger-position-repeat | `44 c1 00 c4` (body) | 0x25 | enum | Window passenger |  |  |  |
| door-front-right-lock | `44 c1 00 c4` (body) | 0x00 | enum | Door front right |  |  |  |
| door-front-right-open | `44 c1 00 c4` (body) | 0x01 | enum | Door front right |  |  |  |
| door-driver-lock | `44 c1 00 c4` (body) | 0x02 | enum | Door driver |  |  |  |
| door-driver-open | `44 c1 00 c4` (body) | 0x03 | enum | Door driver |  |  |  |
| door-rear-left-lock | `44 c1 00 c4` (body) | 0x04 | enum | Door rear left |  |  |  |
| door-rear-left-open | `44 c1 00 c4` (body) | 0x05 | enum | Door rear left |  |  |  |
| door-rear-right-lock | `44 c1 00 c4` (body) | 0x07 | enum | Door rear right |  |  |  |
| door-rear-right-open | `44 c1 00 c4` (body) | 0x08 | enum | Door rear right |  |  |  |
| trunk | `44 c1 00 c4` (body) | 0x06 | enum | Trunk |  |  |  |
| hood | `44 c1 00 c4` (body) | 0x11 | enum | Hood |  |  |  |
| charge-port | `44 c1 00 c4` (body) | 0x49 | enum | Charge port |  |  | stock BODY CDM_HS_OpnClsState |
| open-doors | `01 8a 01 81` (system_rx) | 0x2f | bits | Open doors |  |  |  |
| gear | `50 c4 00 d0` (gear_node) | 0x4a | enum | Gear |  |  |  |
| driving-regulation | `01 8a 01 81` (system_rx) | 0x03 | flag | Driving regulation |  |  | stock SYS_REGULATOIN_STATUS_M (0x8103) -> RegulationService |
| gear-status | `01 8a 01 81` (system_rx) | 0x26 | flag | Out of park |  |  | stock SYS_GEAR_STATUS_M (0x8126); 0/1 on this car |
| driving-regulation-b | `01 8a 01 81` (system_rx) | 0x9a | flag | Driving regulation B |  |  | stock SYS_REGULATION_B_STATUS_M (0x819a) -> RegulationService |
| out-of-park-body | `44 c1 00 c4` (body) | 0x10 | flag | Out of park |  |  | stock BODY C_PpositionClutch |
| reverse-active | `01 8a 01 81` (system_rx) | 0x1b | flag | Reverse |  |  |  |
| light-sensor | `01 8a 01 81` (system_rx) | 0x95 | flag | Light sensor |  |  | stock SYS 0x8195 -> VideoSetupService onIlluminateStatus |
| parking-brake | `01 8a 01 81` (system_rx) | 0x29 | flag | Parking brake |  |  | stock SYS_PARKING_STATUS_M (0x8129) -> onParkingStatus |
| rear-camera | `01 c4 01 81` (camera) | 0x51 | enum | Rear camera |  |  |  |

## Keys

| Kind | Type | Code | Label | Key / up / down |
| --- | --- | --- | --- | --- |
| push | 0x00 | 0x01 | Volume knob | 113 |
| push | 0x00 | 0x02 | Seek < | 165 |
| push | 0x00 | 0x03 | Track > | 163 |
| push | 0x00 | 0x04 | Map | 187 |
| push | 0x00 | 0x05 | Nav | 102 |
| push | 0x01 | 0x01 | Tune knob | 28 |
| push | 0x01 | 0x02 | Radio | 188 |
| push | 0x01 | 0x03 | Media | 189 |
| push | 0x01 | 0x04 | Star | 190 |
| push | 0x01 | 0x05 | Setup | 192 |
| push | 0x02 | 0x02 | Wheel up | 163 |
| push | 0x02 | 0x03 | Wheel down | 165 |
| push | 0x02 | 0x04 | Wheel mode | 164 |
| push | 0x02 | 0x05 | Wheel volume push | 113 |
| push | 0x02 | 0x06 | Wheel volume up | 115 |
| push | 0x02 | 0x07 | Wheel volume down | 114 |
| push | 0x02 | 0x08 | Wheel voice | 183 |
| push | 0x02 | 0x0a | Wheel call | 184 |
| push | 0x02 | 0x0b | Wheel star | 191 |
| knob | 0x08 | 0x01 | Tune knob | 185 / 186 |
| knob | 0x09 | 0x01 | Volume knob | 115 / 114 |

## Profile (sent routinely)

| Name | Every | Frame | Template | Opt-in | Replaces | Status | Ref |
| --- | --- | --- | --- | --- | --- | --- | --- |
| poll | 1s | `ff 88 0c 01 0c 5c 00 01 2b` |  |  |  | 🟢 captured | logcat MicomD 2026-10-16; strace 2026-11-07 identical |
| ack | 600ms | `ff 8f 0d 01 0d 03 00 0a ff ff ff 0e 03 ff ff 03 ff 76` |  |  |  | 🟢 captured | logcat MicomD 2026-10-16 |
| tbt-sub-info | 600ms | `ff 8f 0d 01 0d 03 00 0a ff ff ff 3f 03 ff ff 03 ff 47` |  | code | ack | 🟡 code | stock GpmNaviTBTManager / ClusterService\$NaviCluster TBTSubInfo packer (hmg_nemesis projection-tbt, stock automotive-service smali) |
| clock-sec | 1s |  | ff 88 0c 01 0c 09 00 06 {weekday_bit} {hour_shl3} {minute} {second} 80 .. | clock |  | 🟢 captured | logcat MicomD 2026-10-16 20:01:16-17; stock micomd strace 2026-11-07; stock HEVService clock (0x0C09, CAN DB generation 2) |
| clock | 1s |  | ff c2 43 00 43 33 00 0c 02 02 {hour} {minute} {second} {month} 01 {year2} {day} 00 02 .. | clock |  | 🟢 captured | logcat MicomD 2026-10-16 20:01; strace 2026-11-07 matches the unit's clock |

## Send (the control socket may send)

| Name | Frame | Pattern | Status | Ref |
| --- | --- | --- | --- | --- |
| sys-av-power |  | `ff 8a 01 01 01 02 00 02 [00-ff] ..` | 🟠 inferred | stock SystemService.requestChangePwrStatus on every AV power transition (MicomPowerService): [0 POWEROFF, 1 AVOFF, 2 AVON]; the micom stores it as EEPROM 0x1ad (EV6 micom dispatcher cmd 0x02, firmware emulation) |
| rear-camera-reset | `ff 8a 01 01 01 05 00 01 70` |  | 🟠 inferred | jadx SystemService |
| last-info-init | `ff 8a 01 01 01 07 00 01 72` |  | 🟠 inferred | jadx SystemService |
| variant-code-save |  | `ff 8a 01 01 01 18 00 02 [00-ff] ..` | 🟠 inferred | jadx SystemService. The micom's cmd 0x18 handler (V002.208 build, 0x7892a) overwrites payload bytes 0-1 with the build's own vehicle and country (0xcc, 6 on the EV6 CAN build), copies bytes 2-12 into the variant record in RAM (0x40011964) and stores 20 bytes through its key-value routine (0xa52f0). The store is an SPI memory on DSPI 0xFFFA0000, chip select 0 (write enable 0x06, then write 0x02 with a 16-bit address, the record at 0x0000). In emulation the micom writes the new record there, then writes the previous values back (options a2 00 00 80, language en) a moment later, then zero-fills a table of 28-byte entries from address 0x0800 up. That second write is the handler's own follow-up: after the first save it calls 0x399a(2, 0), a configuration (re)initialisation routine whose modes 0 and 2 skip its signature checks (version 301, vehicle 0xcc, country 6, a build signature) and go through 0x3320, which saves the record again; the handler then posts event 0xc3 with 8, the VARIANT_SAVE boot reason, and resumes. No CPU-driven SPI read follows (DMA reads would not show in the trace), and the flag byte at 0x40016cbd does not change it. The second record is not a reload: 0x3320 reads hardware inputs through the peripheral driver (pins 0x76 and 0x43 among them) and rebuilds the record from those and ROM defaults. In emulation raising pin 118 clears bit 7 of the first option byte (a2 becomes 22), pin 67 clears bit 5 (a2 becomes 82), both give 02: the Navigation and Internal amp bits follow those two pins (active low), the language and the rest are defaults. Traced after a save with a language other than the default: write 1 keeps the sent options and language, write 2 is byte-identical to the cold-boot record, so the saved language and option bits are gone from storage. The same memory holds a 4-byte pointer at 0x001c (zero at init) and an 8-byte-entry event log from 0x1400, which includes the cmd 0x18 itself. The 01/03 a2/a4/ac frames and the 424-byte writes at 0x0100 and 0x0300 on the same bus go to the radio DSP, not the memory. With the memory modelled (micom-run --spi-mem), a save with language ko leaves cc06 0000 a200 0080 0000 656e 4e5a in it, and a cold boot on that memory reads the record back (its bytes show in the 0x17 reply) with the language en: the saved language and option bits do not survive a reboot in emulation. |
| spi-sending-stop | `ff 8a 01 01 01 1e 00 01 6b` |  | 🟡 code | SystemService sends it only on android.intent.action.ACTION_SHUTDOWN (log: request SPI sending stop; its sole caller, a BroadcastReceiver). The micom's cmd 0x1e handler (V002.208 build, 0x78abc) waits and then runs a peripheral setup routine from RAM state; in emulation it sends no reply and nothing else changes (the DSPI is barely modelled). SPI is the micom's bus to the Dirana and Saturn radio ICs. |
| vbus-off-on | `ff 8a 01 01 01 28 00 01 5d` |  | 🟠 inferred | jadx SystemService |
| cpu-alive-start | `ff 8a 01 01 01 11 00 01 64` |  | 🟡 code | SystemService.requestCPUAliveTransStart: sendPacket(-118, 1, 0x111); EV6 micom firmware: dispatcher cmd 0x11 clears its alive-off flag, alive requests follow (firmware emulation) |
| cpu-alive-stop | `ff 8a 01 01 01 10 00 01 65` |  | 🟡 code | SystemService.requestCPUAliveTransStop: sendPacket(-118, 1, 0x110); EV6 micom firmware: dispatcher cmd 0x10 sets the flag again |
| module-version-request | `ff 8a 01 01 01 74 00 02 00 02` |  | 🟡 code | EV6 V015.011 HKMC_EngineerMode VersionModule.requestVersion; never captured |
| touch-version-request | `ff 8a 01 01 01 96 00 02 00 e0` |  | 🟡 code | EV6 V015.011 HKMC_EngineerMode TouchVersionInfo (MDSVM_TouchVersion); never captured |
| version-info-request | `ff 8a 01 01 01 16 00 01 63` |  | 🟡 code | EV6 V015.011 SystemService.requestVersion -> requestDeviceVersion; never captured |
| part-number-request | `ff 8a 01 01 01 99 00 01 ec` |  | 🟡 code | SystemService.requestPartNumber: sendPacket(-118, 1, 0x199); never captured |
| vehicle-trim-request | `ff 8a 01 01 01 75 00 01 00` |  | 🟡 code | SystemService.requestVehiceTrimInfo: sendPacket(-118, 1, 0x175); never captured |
| regulation-type-request | `ff 8a 01 01 01 89 00 01 fc` |  | 🟡 code | SystemService.requestRegulationTypeBStatus: sendPacket(-118, 1, 0x189); its 0x8189 answer is captured unprompted, the request itself is not |
| monitor-backlight-set |  | `ff 8c 08 01 08 02 00 02 [00-01] ..` | 🟡 code | stock lights.tcc803x.so set_backlight_state: MON_SET_BACKLIGHT_C 0x0802, payload 1 on, 0 off; never captured |
| audio-mic-volume-set |  | `ff 85 02 01 02 20 00 02 [20-62] ..` | 🟡 code | stock MicomAudioService\$DspMicThreadRunner: sendPacket func 0x0220 (AUDIO_SET_MIC_VOLUME_C) with level step*2+0x20, 0x34 for step 100; never captured |
| micom-charge-request |  | `ff 8a 01 01 01 76 00 02 [00-01] ..` | 🟡 code | stock HKMC_DMClient_OTA: IMicomDataService.sendMicomData(0x8a, 1, 1, 1, 0x76, [1 or 0]) from IMicomDataServiceHandler.reqeustMicomToCharge(true/false); never captured, and the EV6 firmware sends no reply in emulation (only its periodic 0x1a and 0x9c frames follow) |
| hev-status-request | `ff 88 0c 01 0c 01 00 01 76` |  | 🟠 inferred | HEVService requestInitHevStatus: func 0x0c01, empty payload; answered by 0x8c01; the EV6 micom firmware answers it in emulation (cmd 0x01, 182 bytes) |
| usm-unit-temperature-celsius | `ff 92 11 01 11 11 00 03 02 01 7d` |  | 🟢 captured | temperature_unit value 1; the display went to Celsius and the micom answered with a Units (USM) delta (temperature code 0) |
| usm-unit-temperature-fahrenheit | `ff 92 11 01 11 11 00 03 02 02 7e` |  | 🟢 captured | temperature_unit value 2; the display went to Fahrenheit and the micom answered with a Units (USM) delta (temperature code 1) |
| usm-unit-distance-miles | `ff 92 11 01 11 11 00 03 01 01 7e` |  | 🟢 captured | distance_speed_unit value 1; the cluster showed mph and the micom answered with a Units (USM) delta (distance code 1) |
| usm-unit-distance-km | `ff 92 11 01 11 11 00 03 01 02 7d` |  | 🟢 captured | distance_speed_unit value 2; the cluster showed kph and the micom answered with a Units (USM) delta (distance code 2) |
| usm-lamp-headlight-delay-off | `ff 92 11 01 11 0d 00 03 03 01 60` |  | 🟢 captured | lights_headlight_delay value 1; the setting went off and the micom answered with USM_Light_SET_Lamp_M_RESP |
| usm-lamp-headlight-delay-on | `ff 92 11 01 11 0d 00 03 03 02 63` |  | 🟢 captured | lights_headlight_delay value 2; the setting went on and the micom answered with USM_Light_SET_Lamp_M_RESP; value 3 gets no reply |
| usm-lamp-high-beam-assist-off | `ff 92 11 01 11 0d 00 03 06 01 65` |  | 🟢 captured | lights_high_beam_assist value 1; the setting went off and the micom answered with USM_Light_SET_Lamp_M_RESP |
| usm-lamp-high-beam-assist-on | `ff 92 11 01 11 0d 00 03 06 02 66` |  | 🟢 captured | lights_high_beam_assist value 2; the setting went on and the micom answered with USM_Light_SET_Lamp_M_RESP; value 3 gets no reply |
| usm-lamp-one-touch-turn-signal-off | `ff 92 11 01 11 0d 00 03 01 01 62` |  | 🟢 captured | lights_one_touch_turn_signal value 1; the menu showed off and the micom answered with USM_Light_SET_Lamp_M_RESP |
| usm-lamp-one-touch-turn-signal-3-flashes | `ff 92 11 01 11 0d 00 03 01 02 61` |  | 🟢 captured | lights_one_touch_turn_signal value 2; the menu showed 3 flashes and the micom answered with USM_Light_SET_Lamp_M_RESP |
| usm-lamp-one-touch-turn-signal-5-flashes | `ff 92 11 01 11 0d 00 03 01 03 60` |  | 🟢 captured | lights_one_touch_turn_signal value 3; the menu showed 5 flashes and the micom answered with USM_Light_SET_Lamp_M_RESP |
| usm-lamp-one-touch-turn-signal-7-flashes | `ff 92 11 01 11 0d 00 03 01 04 67` |  | 🟢 captured | lights_one_touch_turn_signal value 4; the menu showed 7 flashes and the micom answered with USM_Light_SET_Lamp_M_RESP; 5 not tried |
| usm-convenience-driver-approach-off | `ff 92 11 01 11 0f 00 03 05 01 64` |  | 🟢 captured | convenience_enable_on_driver_approach value 1; the setting went off and the micom answered with USM_Convenience_SET_ETC_M_RESP |
| usm-convenience-driver-approach-on | `ff 92 11 01 11 0f 00 03 05 02 67` |  | 🟢 captured | convenience_enable_on_driver_approach value 2; the setting went on and the micom answered with USM_Convenience_SET_ETC_M_RESP; value 3 gets no reply |
| usm-convenience-door-unlock-off | `ff 92 11 01 11 0f 00 03 04 01 65` |  | 🟢 captured | convenience_enable_on_door_unlock value 1; the setting went off and the micom answered with USM_Convenience_SET_ETC_M_RESP |
| usm-convenience-door-unlock-on | `ff 92 11 01 11 0f 00 03 04 02 66` |  | 🟢 captured | convenience_enable_on_door_unlock value 2; the setting went on and the micom answered with USM_Convenience_SET_ETC_M_RESP; value 3 gets no reply; with it off the micom reports driver approach as 3 and the menu blanks and disables it, back to 2 when on |
| usm-convenience-driver-seat-easy-access-off | `ff 92 11 01 11 0f 00 03 02 01 63` |  | 🟢 captured | convenience_seat_easy_access value 1; the menu's Driver Seat Easy Access showed Off and the micom answered with USM_Convenience_SET_ETC_M_RESP |
| usm-convenience-driver-seat-easy-access-normal | `ff 92 11 01 11 0f 00 03 02 02 60` |  | 🟢 captured | convenience_seat_easy_access value 2; the menu's Driver Seat Easy Access showed Normal and the micom answered with USM_Convenience_SET_ETC_M_RESP |
| usm-cluster-link-drive-mode-off | `ff 92 11 01 11 0c 00 03 09 01 6b` |  | 🟢 captured | cluster_theme_auto_set_status value 1; the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 1 for Link to Drive Mode; 1 as off is the USM convention, not read off the menu |
| usm-cluster-link-drive-mode-on | `ff 92 11 01 11 0c 00 03 09 02 68` |  | 🟢 captured | cluster_theme_auto_set_status value 2; the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 2 for Link to Drive Mode |
| usm-cluster-theme-a | `ff 92 11 01 11 24 00 03 01 01 4b` |  | 🟢 captured | cluster_theme_status_new value 1; the cluster's Theme A, answered with USM_CLU_SET_ETC_M_RESP carrying 1 |
| usm-cluster-theme-b | `ff 92 11 01 11 24 00 03 01 02 48` |  | 🟢 captured | cluster_theme_status_new value 2; the cluster's Theme B, answered with USM_CLU_SET_ETC_M_RESP carrying 2 |
| usm-cluster-theme-c | `ff 92 11 01 11 24 00 03 01 03 49` |  | 🟢 captured | cluster_theme_status_new value 3; the cluster's Theme C, answered with USM_CLU_SET_ETC_M_RESP carrying 3 |
| usm-cluster-icy-road-warning-off | `ff 92 11 01 11 0c 00 03 04 01 66` |  | 🟢 captured | cluster_icy_road_warning value 1; the menu's Icy Road Warning went off and the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 1 at offset 4 |
| usm-cluster-icy-road-warning-on | `ff 92 11 01 11 0c 00 03 04 02 65` |  | 🟢 captured | cluster_icy_road_warning value 2; the menu's Icy Road Warning was on and the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 2 at offset 4 |
| usm-cluster-wiper-lights-display-off | `ff 92 11 01 11 0c 00 03 02 01 60` |  | 🟢 captured | cluster_wiper_lights_display value 1; the menu's wiper/lights content selection went from on to off and the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 1 at offset 2; 3, 4 and 0 get no reply |
| usm-cluster-welcome-sound-off | `ff 92 11 01 11 0c 00 03 06 01 64` |  | 🟢 captured | cluster_welcome_sound value 1; the menu's Welcome Sound went off and the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 1 at offset 6 |
| usm-cluster-welcome-sound-on | `ff 92 11 01 11 0c 00 03 06 02 67` |  | 🟢 captured | cluster_welcome_sound value 2; the menu's Welcome Sound went on and the micom answered with USM_Cluster_SET_Content_Vol_M_RESP carrying 2 at offset 6 |
| usm-convenience-tunnel-recirculation-off | `ff 92 11 01 11 0f 00 03 08 01 69` |  | 🟢 captured | the menu's Recirculate Air: Activate Upon Entering Tunnels, off, as the stock UI sent it (2026-12-08); replayed from micom-tap, the micom sent no USM_Convenience_SET_ETC_M_RESP and the menu stayed off |
| usm-convenience-tunnel-recirculation-on | `ff 92 11 01 11 0f 00 03 08 02 6a` |  | 🟢 captured | the menu's Recirculate Air: Activate Upon Entering Tunnels, on, as the stock UI sent it (2026-12-08); replayed from micom-tap, the micom sent no USM_Convenience_SET_ETC_M_RESP and the menu stayed off |
| usm-seat-eco-mode-off | `ff 92 11 01 11 22 00 03 01 01 4d` |  | 🟢 captured | climate_control_eco_mode value 1; the menu's Eco Mode went off and the micom answered USM_Seat_ETC_M_RESP with 0 at offset 2 |
| usm-seat-eco-mode-on | `ff 92 11 01 11 22 00 03 01 02 4e` |  | 🟢 captured | climate_control_eco_mode value 2; the menu's Eco Mode went on and the micom answered USM_Seat_ETC_M_RESP with 1 at offset 2 |
| usm-door-auto-lock-on-speed | `ff 92 11 01 11 09 00 03 01 02 65` |  | 🟢 captured | door_auto_lock value 2; the menu's Auto Lock showed Enable on Speed and the micom answered USM_DrTk_SET_M_RESP with 2 at offset 17 |
| usm-door-auto-lock-on-shift | `ff 92 11 01 11 09 00 03 01 03 64` |  | 🟢 captured | door_auto_lock value 3; the menu's Auto Lock showed Enable on Shift and the micom answered USM_DrTk_SET_M_RESP with 3 at offset 17 |
| usm-door-auto-unlock-off | `ff 92 11 01 11 09 00 03 02 01 65` |  | 🟢 captured | door_auto_unlock value 1; the menu's Auto Unlock showed Off and the micom answered USM_DrTk_SET_M_RESP with 1 at offset 18 |
| usm-door-auto-unlock-at-vehicle-off | `ff 92 11 01 11 09 00 03 02 02 66` |  | 🟢 captured | door_auto_unlock value 2; the menu's Auto Unlock showed Enable at Vehicle Off and the micom answered USM_DrTk_SET_M_RESP with 2 at offset 18 |
| usm-door-auto-unlock-on-shift-to-p | `ff 92 11 01 11 09 00 03 02 03 67` |  | 🟢 captured | door_auto_unlock value 3; the menu's Auto Unlock showed Enable on Shift to P and the micom answered USM_DrTk_SET_M_RESP with 3 at offset 18 |
| usm-door-two-press-unlock-off | `ff 92 11 01 11 09 00 03 06 01 61` |  | 🟢 captured | door_two_press_unlock value 1; the menu's Two Press Unlock went off and the micom answered USM_DrTk_SET_M_RESP with 1 at offset 19 |
| usm-door-two-press-unlock-on | `ff 92 11 01 11 09 00 03 06 02 62` |  | 🟢 captured | door_two_press_unlock value 2; the menu's Two Press Unlock went on (the end state) and the micom answered USM_DrTk_SET_M_RESP with 2 at offset 19 |
| usm-door-remote-window-off | `ff 92 11 01 11 25 00 03 01 01 4a` |  | 🟢 captured | door_remote_window value 1; the menu's Remote Window Control went off and the micom answered USM_DrTk_SET_ETC_M_RESP with 1 at offset 2 |
| usm-door-remote-window-on | `ff 92 11 01 11 25 00 03 01 02 49` |  | 🟢 captured | door_remote_window value 2; the menu's Remote Window Control went on (the end state) and the micom answered USM_DrTk_SET_ETC_M_RESP with 2 at offset 2 |
| usm-convenience-rear-occupant-alert-off | `ff 92 11 01 11 2b 00 03 00 01 45` |  | 🟢 captured | convenience_rear_occupant_alert_new value 1; the micom answered USM_Convenience_SET_ETC_ADD_M_RESP with 1 at offset 1 |
| usm-convenience-rear-occupant-alert-on | `ff 92 11 01 11 2b 00 03 00 02 46` |  | 🟢 captured | convenience_rear_occupant_alert_new value 2; the menu's rear occupant alert was on (the end state) and the micom answered USM_Convenience_SET_ETC_ADD_M_RESP with 2 at offset 1 |
| usm-cluster-service-interval-reset | `ff 92 11 01 11 0a 00 05 05 00 00 01 67` |  | 🟢 captured | the menu's Reset Service Interval, as the stock UI sent it (2026-12-08); no USM_Cluster_SET_Service_M_RESP followed; not replayed from micom-tap |
| usm-cluster-service-interval-off | `ff 92 11 01 11 0a 00 05 02 00 00 01 60` |  | 🟢 captured | the menu's Service Interval disabled, as the stock UI sent it (2026-12-08); the micom answered USM_Cluster_SET_Service_M_RESP with 1 at offset 2 |
| usm-cluster-service-interval-on | `ff 92 11 01 11 0a 00 05 02 00 00 02 63` |  | 🟢 captured | the menu's Service Interval enabled (the end state), as the stock UI sent it (2026-12-08); the micom answered USM_Cluster_SET_Service_M_RESP with 2 at offset 2 |
| usm-convenience-wireless-charging-front-off | `ff 92 11 01 11 0f 00 03 06 01 67` |  | 🟢 captured | convenience_wireless_charging_system_front value 1; the menu's wireless charging went off and the micom answered USM_Convenience_SET_ETC_M_RESP with 1 at offset 6 |
| usm-convenience-wireless-charging-front-on | `ff 92 11 01 11 0f 00 03 06 02 64` |  | 🟢 captured | convenience_wireless_charging_system_front value 2; the menu's wireless charging went on and the micom answered USM_Convenience_SET_ETC_M_RESP with 2 at offset 6 |
| usm-convenience-driver-seat-easy-access-extended | `ff 92 11 01 11 0f 00 03 02 03 61` |  | 🟢 captured | convenience_seat_easy_access value 3; the menu's Driver Seat Easy Access showed Extended and the micom answered with USM_Convenience_SET_ETC_M_RESP |
| av-mute-set | `ff 85 02 01 02 0b 00 03 02 01 70` |  | 🟢 captured | stock micomd strace, source switch |
| mode-bt-stream | `ff 85 02 01 02 01 00 03 0e 00 77` |  | 🟢 captured | stock micomd strace, source switch (Media); AudioMode BT_STREAM |
| mode-am | `ff 85 02 01 02 01 00 03 01 00 78` |  | 🟢 captured | stock micomd strace, source switch (Radio); AudioMode AM |
| av-mute-release | `ff 85 02 01 02 38 00 03 02 00 42` |  | 🟢 captured | stock micomd strace, source switch |
| boot-mode-request | `ff 8a 01 01 01 01 00 01 74` |  | 🟡 code | SystemService.requestBootMode: sendPacket(-118, 1, 0x101), again after 2000 ms; EV6 micom firmware: dispatcher cmd 0x01 sets the link flag and answers 0x8101 with its last mode, mute and volume (firmware emulation) |
| climate-status-request | `ff c2 43 00 43 00 00 02 01 3e` |  | 🟠 inferred | DATCService All_Datc_Req (TE_TX_IL 0x00, [01]) 500 ms after IGN1 on, once more 1.5 s later; answered by All_Datc_Resp (0x00); the EV6 micom firmware answers it in emulation (cmd 0x00, 90 bytes) |
| bcan-valid-request | `ff 8e 0b 01 0b c7 00 02 c7 72` |  | 🟠 inferred | BCMService B-CAN validity request (0x0bc7 [c7]) at micom ready, every 1 s until 0x8bc7 [1] = 1; the EV6 micom firmware answers it in emulation (cmd 0xc7, 3 bytes) |
| body-status-request | `ff c1 44 00 44 05 00 01 3a` |  | 🟠 inferred | BCMService All_B_CAN_Req (TE_TX_IL 0x05, empty) once B-CAN is valid; answered by ALL_BCM_Resp (0xc40c); the EV6 micom firmware answers it in emulation (cmd 0x0c, 102 bytes) |
| usm-units-request | `ff 92 11 01 11 11 00 03 fa fa 7e` |  | 🟠 inferred | USMService read-all (0x1111 Unit_SET_C_REQ [fa fa]) 2 s after IGN on; answered by 0x9111 with [0] = fa; the EV6 micom firmware answers it in emulation (cmd 0x11, 8 bytes) |
| ev-schedule-settings-request | `ff 88 0c 01 0c 53 00 01 24` |  | 🟠 inferred | HEVService requestInitG3Messages (CAN DB generation > 0, at micom ready): func 0x0c53, empty payload; answered by 0x8c53; the EV6 micom firmware answers it in emulation (cmd 0x53, 8 bytes) |
| ev-charge-window-request | `ff 88 0c 01 0c 54 00 01 23` |  | 🟠 inferred | HEVService requestInitG3Messages (CAN DB generation > 0, at micom ready): func 0x0c54, empty payload; answered by 0x8c54; the EV6 micom firmware answers it in emulation (cmd 0x54, 8 bytes) |
| mode-usb | `ff 85 02 01 02 01 00 03 09 00 70` |  | 🟠 inferred | MicomAudioService audio mode USB |
| mode-music | `ff 85 02 01 02 01 00 03 12 00 6b` |  | 🟠 inferred | MicomAudioService audio mode MUSIC |
| av-mute-release-0b | `ff 85 02 01 02 0b 00 03 02 00 71` |  | 🟠 inferred | 0x020B mute control: AV, RELEASE |
| amp-mute-release | `ff 85 02 01 02 0b 00 03 01 00 72` |  | 🟠 inferred | 0x020B mute control: AMP, RELEASE |
| amp-mute-set | `ff 85 02 01 02 0b 00 03 01 01 73` |  | 🟠 inferred | 0x020B mute control: AMP, SET |

