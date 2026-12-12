package tempest

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestVerifyRequest(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	client := &Client{
		bufferPool: &sync.Pool{
			New: func() any {
				return new(bytes.Buffer)
			},
		},
		readerPool: &sync.Pool{
			New: func() any {
				return new(io.LimitedReader)
			},
		},
	}

	timestamp := "1234567890"
	body := []byte(`{"type":1}`)
	msg := append([]byte(timestamp), body...)
	sig := ed25519.Sign(priv, msg)
	sigHex := hex.EncodeToString(sig)

	t.Run("Valid request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		req.Header.Set("X-Signature-Ed25519", sigHex)
		req.Header.Set("X-Signature-Timestamp", timestamp)

		resBody, buf, verified := client.verifyRequest(req, pub, 1024)
		if !verified {
			t.Fatal("expected verification to succeed")
		}
		if !bytes.Equal(resBody, body) {
			t.Fatalf("expected body %s, got %s", body, resBody)
		}
		client.releaseBuffer(buf)
	})

	t.Run("Invalid signature", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		req.Header.Set("X-Signature-Ed25519", "invalid")
		req.Header.Set("X-Signature-Timestamp", timestamp)

		_, _, verified := client.verifyRequest(req, pub, 1024)
		if verified {
			t.Fatal("expected verification to fail")
		}
	})

	t.Run("Malformed hex or missing timestamp", func(t *testing.T) {
		badSig := make([]byte, ed25519.SignatureSize)
		badHex := hex.EncodeToString(badSig)

		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		req.Header.Set("X-Signature-Ed25519", badHex)
		if _, _, ok := client.verifyRequest(req, pub, 1024); ok {
			t.Fatal("expected failure without timestamp")
		}

		req2 := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		req2.Header.Set("X-Signature-Ed25519", "zz"+badHex[2:])
		req2.Header.Set("X-Signature-Timestamp", timestamp)
		if _, _, ok := client.verifyRequest(req2, pub, 1024); ok {
			t.Fatal("expected failure for non-hex signature")
		}
	})

	t.Run("Body too large", func(t *testing.T) {
		largeBody := make([]byte, 2048)
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(largeBody))
		req.Header.Set("X-Signature-Ed25519", sigHex)
		req.Header.Set("X-Signature-Timestamp", timestamp)

		_, _, verified := client.verifyRequest(req, pub, 1024)
		if verified {
			t.Fatal("expected verification to fail due to truncated body")
		}
	})

	t.Run("Fast verification matches stdlib", func(t *testing.T) {
		fastClient := NewClient(ClientConfig{
			Token:                     testBotToken("123456789012345678"),
			PublicKey:                 hex.EncodeToString(pub),
			FastSignatureVerification: true,
		})
		t.Cleanup(func() {
			_ = fastClient.Shutdown(context.Background())
		})

		validReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		validReq.Header.Set("X-Signature-Ed25519", sigHex)
		validReq.Header.Set("X-Signature-Timestamp", timestamp)
		resBody, buf, verified := fastClient.verifyRequest(validReq, pub, 1024)
		if !verified || !bytes.Equal(resBody, body) {
			t.Fatalf("fast verification failed for a valid request (verified=%t)", verified)
		}
		fastClient.releaseBuffer(buf)

		tamperedBody := append([]byte(nil), body...)
		tamperedBody[len(tamperedBody)-2] = '2'
		tamperedReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(tamperedBody))
		tamperedReq.Header.Set("X-Signature-Ed25519", sigHex)
		tamperedReq.Header.Set("X-Signature-Timestamp", timestamp)
		if _, _, ok := fastClient.verifyRequest(tamperedReq, pub, 1024); ok {
			t.Fatal("fast verification accepted a tampered body")
		}

		// Differential check: both verifiers must agree on every mutated
		// signature/body, including non-canonical and small-order edge cases.
		for i := range 64 {
			mutatedSig := append([]byte(nil), sig...)
			mutatedSig[i%len(mutatedSig)] ^= byte(1 << (i % 8))
			mutatedBody := append([]byte(nil), body...)
			if i%4 == 0 {
				mutatedBody[i%len(mutatedBody)] ^= 0x01
			}

			stdReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(mutatedBody))
			stdReq.Header.Set("X-Signature-Ed25519", hex.EncodeToString(mutatedSig))
			stdReq.Header.Set("X-Signature-Timestamp", timestamp)
			_, stdBuf, stdOK := client.verifyRequest(stdReq, pub, 1024)
			client.releaseBuffer(stdBuf)

			fastReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(mutatedBody))
			fastReq.Header.Set("X-Signature-Ed25519", hex.EncodeToString(mutatedSig))
			fastReq.Header.Set("X-Signature-Timestamp", timestamp)
			_, fastBuf, fastOK := fastClient.verifyRequest(fastReq, pub, 1024)
			fastClient.releaseBuffer(fastBuf)

			if stdOK != fastOK {
				t.Fatalf("verifiers disagree on mutation %d: stdlib=%t fast=%t", i, stdOK, fastOK)
			}
		}
	})
}

func BenchmarkVerifyRequest(b *testing.B) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		b.Fatal(err)
	}

	timestamp := "1234567890"
	body := bytes.Repeat([]byte(`{"type":2,"data":{"custom_id":"bench:1","component_type":2}}`), 16)
	msg := append([]byte(timestamp), body...)
	sigHex := hex.EncodeToString(ed25519.Sign(priv, msg))

	stdClient := &Client{
		bufferPool: &sync.Pool{New: func() any { return new(bytes.Buffer) }},
		readerPool: &sync.Pool{New: func() any { return new(io.LimitedReader) }},
	}
	fastClient := NewClient(ClientConfig{
		Token:                     testBotToken("123456789012345678"),
		PublicKey:                 hex.EncodeToString(pub),
		FastSignatureVerification: true,
	})
	b.Cleanup(func() {
		_ = fastClient.Shutdown(context.Background())
	})

	run := func(b *testing.B, client *Client) {
		b.ReportAllocs()
		for b.Loop() {
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
			req.Header.Set("X-Signature-Ed25519", sigHex)
			req.Header.Set("X-Signature-Timestamp", timestamp)

			_, buf, ok := client.verifyRequest(req, pub, 1<<20)
			if !ok {
				b.Fatal("verification failed")
			}
			client.releaseBuffer(buf)
		}
	}

	b.Run("stdlib", func(b *testing.B) { run(b, stdClient) })
	b.Run("fast", func(b *testing.B) { run(b, fastClient) })
}
