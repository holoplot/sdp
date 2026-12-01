package sdp

import "testing"

func TestDecodeOriginLargeSessionID(t *testing.T) {
	const in = "v=0\r\no=- 11409895841274723886 12409895841274723886 IN IP4 192.168.100.54\r\ns=x\r\nt=0 0\r\n"
	s, err := DecodeSession([]byte(in), nil)
	if err != nil {
		t.Fatal(err)
	}
	var m Message
	if err := (&Decoder{s: s}).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if m.Origin.SessionID != 11409895841274723886 {
		t.Fatalf("unexpected sess-id %d", m.Origin.SessionID)
	}
	if m.Origin.SessionVersion != 12409895841274723886 {
		t.Fatalf("unexpected sess-version %d", m.Origin.SessionVersion)
	}
}
