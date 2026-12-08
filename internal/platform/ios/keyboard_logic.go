package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// mapKeyboardTraits converts UIKit UITextInputTraits and UIInputViewController
// flags into the driver's portable KeyboardTraits.
func mapKeyboardTraits(keyboardType, returnKeyType, autocapType, appearance int, secure, fullAccess, needsSwitch bool) driver.KeyboardTraits {
	var kind driver.KeyboardInputKind
	switch keyboardType {
	case 1: // UIKeyboardTypeASCIICapable
		kind = driver.KeyboardInputASCII
	case 2: // UIKeyboardTypeNumbersAndPunctuation
		kind = driver.KeyboardInputNumbersAndPunctuation
	case 3: // UIKeyboardTypeURL
		kind = driver.KeyboardInputURL
	case 4, 11: // UIKeyboardTypeNumberPad, UIKeyboardTypeASCIICapableNumberPad
		kind = driver.KeyboardInputNumberPad
	case 5: // UIKeyboardTypePhonePad
		kind = driver.KeyboardInputPhonePad
	case 7: // UIKeyboardTypeEmailAddress
		kind = driver.KeyboardInputEmail
	case 8: // UIKeyboardTypeDecimalPad
		kind = driver.KeyboardInputDecimalPad
	case 10: // UIKeyboardTypeWebSearch
		kind = driver.KeyboardInputWebSearch
	default:
		kind = driver.KeyboardInputDefault
	}

	var ret driver.KeyboardReturnKey
	switch returnKeyType {
	case 1: // UIReturnKeyGo
		ret = driver.KeyboardReturnGo
	case 3: // UIReturnKeyJoin
		ret = driver.KeyboardReturnJoin
	case 4: // UIReturnKeyNext
		ret = driver.KeyboardReturnNext
	case 5: // UIReturnKeyRoute
		ret = driver.KeyboardReturnRoute
	case 6: // UIReturnKeySearch
		ret = driver.KeyboardReturnSearch
	case 7: // UIReturnKeySend
		ret = driver.KeyboardReturnSend
	case 9: // UIReturnKeyDone
		ret = driver.KeyboardReturnDone
	case 11: // UIReturnKeyContinue
		ret = driver.KeyboardReturnContinue
	default:
		ret = driver.KeyboardReturnDefault
	}

	var autocap driver.KeyboardAutocapitalization
	switch autocapType {
	case 1: // UITextAutocapitalizationTypeWords
		autocap = driver.KeyboardAutocapWords
	case 2: // UITextAutocapitalizationTypeSentences
		autocap = driver.KeyboardAutocapSentences
	case 3: // UITextAutocapitalizationTypeAllCharacters
		autocap = driver.KeyboardAutocapAllCharacters
	default:
		autocap = driver.KeyboardAutocapNone
	}

	return driver.KeyboardTraits{
		Kind:                    kind,
		ReturnKey:               ret,
		Autocapitalization:      autocap,
		Secure:                  secure,
		DarkAppearance:          appearance == 1, // UIKeyboardAppearanceDark
		HasFullAccess:           fullAccess,
		NeedsInputModeSwitchKey: needsSwitch,
	}
}
