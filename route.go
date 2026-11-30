package tempest

import "strconv"

func formatRoute1(prefix string, id uint64, suffix string) string {
	need := len(prefix) + 20 + len(suffix)
	var buf [96]byte
	if need <= len(buf) {
		return string(appendRoute1(buf[:0], prefix, id, suffix))
	}
	return string(appendRoute1(make([]byte, 0, need), prefix, id, suffix))
}

func appendRoute1(dst []byte, prefix string, id uint64, suffix string) []byte {
	dst = append(dst, prefix...)
	dst = strconv.AppendUint(dst, id, 10)
	return append(dst, suffix...)
}

func formatRoute2(p1 string, id1 uint64, p2 string, id2 uint64, suffix string) string {
	need := len(p1) + 20 + len(p2) + 20 + len(suffix)
	var buf [128]byte
	if need <= len(buf) {
		return string(appendRoute2(buf[:0], p1, id1, p2, id2, suffix))
	}
	return string(appendRoute2(make([]byte, 0, need), p1, id1, p2, id2, suffix))
}

func appendRoute2(dst []byte, p1 string, id1 uint64, p2 string, id2 uint64, suffix string) []byte {
	dst = append(dst, p1...)
	dst = strconv.AppendUint(dst, id1, 10)
	dst = append(dst, p2...)
	dst = strconv.AppendUint(dst, id2, 10)
	return append(dst, suffix...)
}

func formatWebhookRoute(appID uint64, token, suffix string) string {
	need := len("/webhooks/") + 20 + 1 + len(token) + len(suffix)
	var buf [320]byte
	if need <= len(buf) {
		return string(appendWebhookRoute(buf[:0], appID, token, suffix))
	}
	return string(appendWebhookRoute(make([]byte, 0, need), appID, token, suffix))
}

func appendWebhookRoute(dst []byte, appID uint64, token, suffix string) []byte {
	dst = append(dst, "/webhooks/"...)
	dst = strconv.AppendUint(dst, appID, 10)
	dst = append(dst, '/')
	dst = append(dst, token...)
	return append(dst, suffix...)
}

func formatWebhookMessageRoute(appID uint64, token string, messageID uint64) string {
	need := len("/webhooks/") + 20 + 1 + len(token) + len("/messages/") + 20
	var buf [352]byte
	if need <= len(buf) {
		return string(appendWebhookMessageRoute(buf[:0], appID, token, messageID))
	}
	return string(appendWebhookMessageRoute(make([]byte, 0, need), appID, token, messageID))
}

func appendWebhookMessageRoute(dst []byte, appID uint64, token string, messageID uint64) []byte {
	dst = append(dst, "/webhooks/"...)
	dst = strconv.AppendUint(dst, appID, 10)
	dst = append(dst, '/')
	dst = append(dst, token...)
	dst = append(dst, "/messages/"...)
	return strconv.AppendUint(dst, messageID, 10)
}
