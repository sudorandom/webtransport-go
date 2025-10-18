package webtransport

const (
	// https://www.ietf.org/archive/id/draft-ietf-webtrans-http3-13.html#section-9.2
	SettingsWtMaxSessions = 0x14e9cd29
	// https://www.ietf.org/archive/id/draft-ietf-webtrans-http3-13.html#section-9.4
	WebTransportStreamType = 0x54
	// https://www.ietf.org/archive/id/draft-ietf-webtrans-http3-13.html#section-9.3
	WTStreamFrameType = 0x41
	// https://www.ietf.org/archive/id/draft-ietf-webtrans-http3-13.html#section-9.6
	CloseSessionCapsuleType = 0x2843
)

const protocolHeader = "webtransport"