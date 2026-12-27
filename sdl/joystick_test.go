package sdl

import "testing"

func TestJoystickGUIDStringRoundTrip(t *testing.T) {
	for _, input := range []string{
		"00000000000000000000000000000000",
		"00112233445566778899aabbccddeeff",
		"030000005e0400008e02000014010000",
	} {
		guid := JoystickGetGUIDFromString(input)
		if got := JoystickGetGUIDString(guid); got != input {
			t.Errorf("JoystickGetGUIDString(%q) = %q, want %q", input, got, input)
		}
	}
}
