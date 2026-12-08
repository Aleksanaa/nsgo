package gamepad

import "strings"

type builtinProfile struct {
	bustype  uint16
	vendor   uint16
	product  uint16
	version  uint16
	name     string
	platform string
	layout   string
}

// Reusable layout templates in SDL GameControllerDB syntax.
const (
	// PlayStation DualShock 4 / DualSense raw HID layout (Windows Raw HID & Web non-standard).
	layoutPlayStationHID = "a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:a3,righttrigger:a4,back:b8,start:b9,leftstick:b10,rightstick:b11,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a5"

	// Nintendo Switch Pro Controller raw HID layout (Windows & Web non-standard).
	layoutSwitchProHID = "a:b0,b:b1,x:b2,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// Nintendo GameCube USB adapter / generic Nintendo-order HID pads.
	layoutGameCubeHID = "a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,start:b9,dpup:b12,dpdown:b14,dpleft:b15,dpright:b13,leftx:a0,lefty:a1,rightx:a5,righty:a2"

	// Logitech Dual Action / F310 / F510 / F710 DirectInput mode.
	layoutLogitechDInput = "a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// DragonRise / Generic USB 12-button gamepad (Linux hid-generic BTN_TRIGGER..BTN_BASE6).
	layoutDragonRiseLinux = "a:b2,b:b1,x:b3,y:b0,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a3,righty:a4"

	// DragonRise / Generic USB 12-button gamepad (Windows Raw HID & Web non-standard).
	layoutDragonRiseHID = "a:b2,b:b1,x:b3,y:b0,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// DragonRise / Generic SNES-style USB pad (axis D-pad, no analog sticks).
	layoutGenericSNES = "a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,back:b8,start:b9,dpleft:-a0,dpright:+a0,dpup:-a1,dpdown:+a1"

	// Buffalo Classic USB SNES-style gamepad.
	layoutBuffaloSNES = "a:b1,b:b0,x:b3,y:b2,leftshoulder:b4,rightshoulder:b5,back:b6,start:b7,dpleft:-a0,dpright:+a0,dpup:-a1,dpdown:+a1"

	// Standard 8BitDo DirectInput layout (Linux / Windows / Web).
	layout8BitDoDInput = "a:b1,b:b0,x:b4,y:b3,leftshoulder:b6,rightshoulder:b7,lefttrigger:b8,righttrigger:b9,back:b10,start:b11,leftstick:b13,rightstick:b14,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// Standard 8BitDo XInput/HID layout on Linux/Web.
	layout8BitDoLinux = "a:b0,b:b1,x:b3,y:b4,leftshoulder:b6,rightshoulder:b7,lefttrigger:a5,righttrigger:a4,back:b10,start:b11,leftstick:b13,rightstick:b14,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// Standard Xbox-order non-standard HID layout (Web / HID).
	layoutXboxHID = "a:b0,b:b1,x:b2,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:a2,righttrigger:a5,back:b6,start:b7,leftstick:b9,rightstick:b10,guide:b8,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a3,righty:a4"

	// Hori Pokken / Horipad Switch-style HID layout.
	layoutHoriSwitchHID = "a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// Google Stadia Controller HID layout.
	layoutStadiaHID = "a:b0,b:b1,x:b2,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:a4,righttrigger:a5,back:b6,start:b7,leftstick:b9,rightstick:b10,guide:b8,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a3"

	// Amazon Luna Controller HID layout.
	layoutLunaHID = "a:b0,b:b1,x:b2,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:a3,righttrigger:a4,back:b6,start:b7,leftstick:b8,rightstick:b9,guide:b10,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1,rightx:a2,righty:a5"
)

// builtinProfiles is the pruned built-in controller database covering common
// PlayStation, Nintendo, Xbox, Logitech, 8BitDo, Hori and generic USB/BT
// controllers across Windows, Linux and Web.
var builtinProfiles = []builtinProfile{
	// Sony DualShock 4 (v1, v2, USB wireless dongle)
	{busUSB, 0x054C, 0x05C4, 0, "PS4 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busBluetooth, 0x054C, 0x05C4, 0, "PS4 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busUSB, 0x054C, 0x05C4, 0, "PS4 Controller", mappingPlatformWeb, layoutPlayStationHID},
	{busUSB, 0x054C, 0x09CC, 0, "PS4 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busBluetooth, 0x054C, 0x09CC, 0, "PS4 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busUSB, 0x054C, 0x09CC, 0, "PS4 Controller", mappingPlatformWeb, layoutPlayStationHID},
	{busUSB, 0x054C, 0x0BA0, 0, "PS4 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busUSB, 0x054C, 0x0BA0, 0, "PS4 Controller", mappingPlatformWeb, layoutPlayStationHID},

	// Sony DualSense & DualSense Edge
	{busUSB, 0x054C, 0x0CE6, 0, "PS5 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busBluetooth, 0x054C, 0x0CE6, 0, "PS5 Controller", mappingPlatformWindows, layoutPlayStationHID},
	{busUSB, 0x054C, 0x0CE6, 0, "PS5 Controller", mappingPlatformWeb, layoutPlayStationHID},
	{busUSB, 0x054C, 0x0DF2, 0, "DualSense Edge", mappingPlatformWindows, layoutPlayStationHID},
	{busBluetooth, 0x054C, 0x0DF2, 0, "DualSense Edge", mappingPlatformWindows, layoutPlayStationHID},
	{busUSB, 0x054C, 0x0DF2, 0, "DualSense Edge", mappingPlatformWeb, layoutPlayStationHID},

	// Sony DualShock 3 / Sixaxis
	{busUSB, 0x054C, 0x0268, 0, "PS3 Controller", mappingPlatformWeb, layoutPlayStationHID},

	// Nintendo Switch Pro Controller & GameCube Adapter
	{busUSB, 0x057E, 0x2009, 0, "Nintendo Switch Pro Controller", mappingPlatformWindows, layoutSwitchProHID},
	{busBluetooth, 0x057E, 0x2009, 0, "Nintendo Switch Pro Controller", mappingPlatformWindows, layoutSwitchProHID},
	{busUSB, 0x057E, 0x2009, 0, "Nintendo Switch Pro Controller", mappingPlatformWeb, layoutSwitchProHID},
	{busUSB, 0x057E, 0x200E, 0, "Joy-Con Charging Grip", mappingPlatformWindows, layoutSwitchProHID},
	{busUSB, 0x057E, 0x200E, 0, "Joy-Con Charging Grip", mappingPlatformWeb, layoutSwitchProHID},
	{busUSB, 0x057E, 0x0337, 0, "Nintendo GameCube Adapter", mappingPlatformWindows, layoutGameCubeHID},
	{busUSB, 0x057E, 0x0337, 0, "Nintendo GameCube Adapter", mappingPlatformLinux, layoutGameCubeHID},
	{busUSB, 0x057E, 0x0337, 0, "Nintendo GameCube Adapter", mappingPlatformWeb, layoutGameCubeHID},

	// Xbox controllers on browsers with non-standard mapping
	{busUSB, 0x045E, 0x028E, 0, "Xbox 360 Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x02D1, 0, "Xbox One Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x02DD, 0, "Xbox One Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x02E0, 0, "Xbox One S Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x02EA, 0, "Xbox One S Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x02FD, 0, "Xbox One S Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x0B12, 0, "Xbox Series X Controller", mappingPlatformWeb, layoutXboxHID},
	{busUSB, 0x045E, 0x0B13, 0, "Xbox Series X Controller", mappingPlatformWeb, layoutXboxHID},

	// Logitech DirectInput controllers (Dual Action, F310, F510, F710)
	{busUSB, 0x046D, 0xC216, 0, "Logitech Dual Action", mappingPlatformWindows, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC216, 0, "Logitech Dual Action", mappingPlatformLinux, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC216, 0, "Logitech Dual Action", mappingPlatformWeb, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC218, 0, "Logitech RumblePad 2", mappingPlatformWindows, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC218, 0, "Logitech RumblePad 2", mappingPlatformLinux, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC218, 0, "Logitech RumblePad 2", mappingPlatformWeb, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC219, 0, "Logitech F710", mappingPlatformWindows, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC219, 0, "Logitech F710", mappingPlatformLinux, layoutLogitechDInput},
	{busUSB, 0x046D, 0xC219, 0, "Logitech F710", mappingPlatformWeb, layoutLogitechDInput},

	// 8BitDo controllers (SN30 Pro, Pro+, Pro 2, Ultimate)
	{busUSB, 0x2DC8, 0x6001, 0, "8BitDo SN30 Pro", mappingPlatformWindows, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x6001, 0, "8BitDo SN30 Pro", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x6001, 0, "8BitDo SN30 Pro", mappingPlatformWeb, layout8BitDoDInput},
	{busBluetooth, 0x2DC8, 0x6101, 0, "8BitDo SN30 Pro", mappingPlatformWindows, layout8BitDoDInput},
	{busBluetooth, 0x2DC8, 0x6101, 0, "8BitDo SN30 Pro", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x6002, 0, "8BitDo SN30 Pro+", mappingPlatformWindows, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x6002, 0, "8BitDo SN30 Pro+", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x6002, 0, "8BitDo SN30 Pro+", mappingPlatformWeb, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x6003, 0, "8BitDo Pro 2", mappingPlatformWindows, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x6003, 0, "8BitDo Pro 2", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x6003, 0, "8BitDo Pro 2", mappingPlatformWeb, layout8BitDoDInput},
	{busBluetooth, 0x2DC8, 0x6006, 0, "8BitDo Pro 2", mappingPlatformWindows, layout8BitDoDInput},
	{busBluetooth, 0x2DC8, 0x6006, 0, "8BitDo Pro 2", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x3010, 0, "8BitDo Ultimate", mappingPlatformWindows, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x3010, 0, "8BitDo Ultimate", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x3010, 0, "8BitDo Ultimate", mappingPlatformWeb, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x3106, 0, "8BitDo Ultimate Wireless", mappingPlatformWindows, layout8BitDoDInput},
	{busUSB, 0x2DC8, 0x3106, 0, "8BitDo Ultimate Wireless", mappingPlatformLinux, layout8BitDoLinux},
	{busUSB, 0x2DC8, 0x3106, 0, "8BitDo Ultimate Wireless", mappingPlatformWeb, layout8BitDoDInput},

	// Generic USB gamepads (DragonRise, GreenAsia, ShanWan, Buffalo)
	{busUSB, 0x0079, 0x0006, 0x0110, "DragonRise Generic USB Joystick", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0079, 0x0006, 0, "DragonRise Generic USB Joystick", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0079, 0x0006, 0, "DragonRise Generic USB Joystick", mappingPlatformWeb, layoutDragonRiseHID},
	{busUSB, 0x0079, 0x0011, 0x0110, "DragonRise USB Gamepad", mappingPlatformLinux, layoutGenericSNES},
	{busUSB, 0x0079, 0x0011, 0, "DragonRise USB Gamepad", mappingPlatformWindows, layoutGenericSNES},
	{busUSB, 0x0079, 0x0011, 0, "DragonRise USB Gamepad", mappingPlatformWeb, layoutGenericSNES},
	{busUSB, 0x0E8F, 0x0003, 0x0110, "GreenAsia USB Joystick", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0E8F, 0x0003, 0, "GreenAsia USB Joystick", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0E8F, 0x0003, 0, "GreenAsia USB Joystick", mappingPlatformWeb, layoutDragonRiseHID},
	{busUSB, 0x0E8F, 0x0012, 0x0110, "GreenAsia USB Gamepad", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0E8F, 0x0012, 0, "GreenAsia USB Gamepad", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0E8F, 0x3013, 0x0110, "GreenAsia USB Gamepad", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0E8F, 0x3013, 0, "GreenAsia USB Gamepad", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0810, 0x0001, 0x0110, "Twin USB Joystick", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0810, 0x0001, 0, "Twin USB Joystick", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0810, 0x0001, 0, "Twin USB Joystick", mappingPlatformWeb, layoutDragonRiseHID},
	{busUSB, 0x0810, 0x0003, 0x0110, "Personal Communication USB Gamepad", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x0810, 0x0003, 0, "Personal Communication USB Gamepad", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0810, 0xE501, 0x0110, "ShanWan USB Gamepad", mappingPlatformLinux, layoutGenericSNES},
	{busUSB, 0x0810, 0xE501, 0, "ShanWan USB Gamepad", mappingPlatformWindows, layoutGenericSNES},
	{busUSB, 0x2563, 0x0575, 0x0110, "ShanWan PC/PS3 Gamepad", mappingPlatformLinux, layoutDragonRiseLinux},
	{busUSB, 0x2563, 0x0575, 0, "ShanWan PC/PS3 Gamepad", mappingPlatformWindows, layoutDragonRiseHID},
	{busUSB, 0x0583, 0x2060, 0x0110, "Buffalo Classic USB Gamepad", mappingPlatformLinux, layoutBuffaloSNES},
	{busUSB, 0x0583, 0x2060, 0, "Buffalo Classic USB Gamepad", mappingPlatformWindows, layoutBuffaloSNES},
	{busUSB, 0x0583, 0x2060, 0, "Buffalo Classic USB Gamepad", mappingPlatformWeb, layoutBuffaloSNES},

	// Hori controllers
	{busUSB, 0x0F0D, 0x0092, 0, "Hori Pokken Tournament DX Pro Pad", mappingPlatformWindows, layoutHoriSwitchHID},
	{busUSB, 0x0F0D, 0x0092, 0, "Hori Pokken Tournament DX Pro Pad", mappingPlatformLinux, layoutHoriSwitchHID},
	{busUSB, 0x0F0D, 0x0092, 0, "Hori Pokken Tournament DX Pro Pad", mappingPlatformWeb, layoutHoriSwitchHID},
	{busUSB, 0x0F0D, 0x00C1, 0, "Horipad for Nintendo Switch", mappingPlatformWindows, layoutHoriSwitchHID},
	{busUSB, 0x0F0D, 0x00C1, 0, "Horipad for Nintendo Switch", mappingPlatformLinux, layoutHoriSwitchHID},
	{busUSB, 0x0F0D, 0x00C1, 0, "Horipad for Nintendo Switch", mappingPlatformWeb, layoutHoriSwitchHID},

	// Google Stadia & Amazon Luna
	{busUSB, 0x18D1, 0x9400, 0, "Google Stadia Controller", mappingPlatformWindows, layoutStadiaHID},
	{busUSB, 0x18D1, 0x9400, 0, "Google Stadia Controller", mappingPlatformLinux, layoutStadiaHID},
	{busUSB, 0x18D1, 0x9400, 0, "Google Stadia Controller", mappingPlatformWeb, layoutStadiaHID},
	{busBluetooth, 0x18D1, 0x9400, 0, "Google Stadia Controller", mappingPlatformWindows, layoutStadiaHID},
	{busBluetooth, 0x18D1, 0x9400, 0, "Google Stadia Controller", mappingPlatformLinux, layoutStadiaHID},
	{busUSB, 0x0171, 0x0419, 0, "Amazon Luna Controller", mappingPlatformWindows, layoutLunaHID},
	{busUSB, 0x0171, 0x0419, 0, "Amazon Luna Controller", mappingPlatformLinux, layoutLunaHID},
	{busUSB, 0x0171, 0x0419, 0, "Amazon Luna Controller", mappingPlatformWeb, layoutLunaHID},
}

func loadBuiltinMappings(db *mappingDB) {
	var sb strings.Builder
	for _, p := range builtinProfiles {
		sb.WriteString(makeSDLGUID(p.bustype, p.vendor, p.product, p.version))
		sb.WriteByte(',')
		sb.WriteString(p.name)
		sb.WriteByte(',')
		sb.WriteString(p.layout)
		if p.platform != "" {
			sb.WriteString(",platform:")
			sb.WriteString(p.platform)
		}
		sb.WriteString(",\n")
	}
	db.addLines(sb.String(), false)
}
