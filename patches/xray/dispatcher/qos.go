package dispatcher

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"sync"
	"time"

	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/transport"
)

const qosConfigEnv = "XRAY_3XUI_QOS_FILE"

type qosFile struct {
	Version int                   `json:"version"`
	Clients map[string]qosAccount `json:"clients"`
}

type qosAccount struct {
	UploadMbps   int64 `json:"uploadMbps"`
	DownloadMbps int64 `json:"downloadMbps"`
}

type accountLimiter struct {
	upload   *tokenBucket
	download *tokenBucket
}

var (
	qosLoadOnce sync.Once
	qosAccounts map[string]*accountLimiter
)

func loadQoSAccounts() {
	qosAccounts = make(map[string]*accountLimiter)
	path := os.Getenv(qosConfigEnv)
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var cfg qosFile
	if err := json.Unmarshal(data, &cfg); err != nil || cfg.Version != 1 {
		return
	}
	for email, account := range cfg.Clients {
		if email == "" {
			continue
		}
		limiter := &accountLimiter{}
		if account.UploadMbps > 0 {
			limiter.upload = newTokenBucket(account.UploadMbps)
		}
		if account.DownloadMbps > 0 {
			limiter.download = newTokenBucket(account.DownloadMbps)
		}
		if limiter.upload != nil || limiter.download != nil {
			qosAccounts[email] = limiter
		}
	}
}

func accountQoS(email string) *accountLimiter {
	if email == "" {
		return nil
	}
	qosLoadOnce.Do(loadQoSAccounts)
	return qosAccounts[email]
}

func applyQoSToDispatchLinks(ctx context.Context, user *protocol.MemoryUser, inboundLink, outboundLink *transport.Link) {
	if user == nil {
		return
	}
	limiter := accountQoS(user.Email)
	if limiter == nil {
		return
	}
	// In the dispatcher pair, the inbound writer carries client upload and
	// the outbound writer carries server download. Wrapping writers keeps the
	// limit at the account level regardless of how many TCP/UDP sessions exist.
	if limiter.upload != nil {
		inboundLink.Writer = &qosWriter{ctx: ctx, writer: inboundLink.Writer, bucket: limiter.upload}
	}
	if limiter.download != nil {
		outboundLink.Writer = &qosWriter{ctx: ctx, writer: outboundLink.Writer, bucket: limiter.download}
	}
}

func applyQoSToDirectLink(ctx context.Context, user *protocol.MemoryUser, link *transport.Link) {
	if user == nil {
		return
	}
	limiter := accountQoS(user.Email)
	if limiter == nil {
		return
	}
	if limiter.upload != nil {
		if reader, ok := link.Reader.(buf.TimeoutReader); ok {
			link.Reader = &qosReader{ctx: ctx, reader: reader, bucket: limiter.upload}
		}
	}
	if limiter.download != nil {
		link.Writer = &qosWriter{ctx: ctx, writer: link.Writer, bucket: limiter.download}
	}
}

type qosWriter struct {
	ctx    context.Context
	writer buf.Writer
	bucket *tokenBucket
}

func (w *qosWriter) WriteMultiBuffer(mb buf.MultiBuffer) error {
	if mb.IsEmpty() {
		return w.writer.WriteMultiBuffer(mb)
	}
	if err := w.bucket.wait(w.ctx, int64(mb.Len())); err != nil {
		buf.ReleaseMulti(mb)
		return err
	}
	return w.writer.WriteMultiBuffer(mb)
}

type qosReader struct {
	ctx    context.Context
	reader buf.TimeoutReader
	bucket *tokenBucket
}

func (r *qosReader) ReadMultiBuffer() (buf.MultiBuffer, error) {
	mb, err := r.reader.ReadMultiBuffer()
	return r.limit(mb, err)
}

func (r *qosReader) ReadMultiBufferTimeout(timeout time.Duration) (buf.MultiBuffer, error) {
	mb, err := r.reader.ReadMultiBufferTimeout(timeout)
	return r.limit(mb, err)
}

func (r *qosReader) limit(mb buf.MultiBuffer, readErr error) (buf.MultiBuffer, error) {
	if mb.IsEmpty() {
		return mb, readErr
	}
	if err := r.bucket.wait(r.ctx, int64(mb.Len())); err != nil {
		buf.ReleaseMulti(mb)
		return nil, err
	}
	return mb, readErr
}

// Preserve Xray's reader-interruption behavior when the wrapped reader
// supports it (for example, pipes used during sniffing).
func (r *qosReader) Interrupt() {
	if interruptible, ok := r.reader.(interface{ Interrupt() }); ok {
		interruptible.Interrupt()
	}
}

type tokenBucket struct {
	mu       sync.Mutex
	rate     float64 // bytes per second
	capacity float64 // one second of rate, allowing a short initial burst
	tokens   float64
	last     time.Time
}

func newTokenBucket(mbps int64) *tokenBucket {
	rate := float64(mbps) * 1_000_000 / 8
	if rate < 1 {
		return nil
	}
	return &tokenBucket{
		rate:     rate,
		capacity: rate,
		tokens:   rate,
		last:     time.Now(),
	}
}

func (b *tokenBucket) wait(ctx context.Context, bytes int64) error {
	if b == nil || bytes <= 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	remaining := float64(bytes)
	for remaining > 0 {
		b.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(b.last).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(b.capacity, b.tokens+elapsed*b.rate)
			b.last = now
		}
		chunk := math.Min(remaining, b.capacity)
		if b.tokens >= chunk {
			b.tokens -= chunk
			b.mu.Unlock()
			remaining -= chunk
			continue
		}
		missing := chunk - b.tokens
		waitFor := time.Duration(math.Ceil(missing / b.rate * float64(time.Second)))
		b.mu.Unlock()
		if waitFor < time.Millisecond {
			waitFor = time.Millisecond
		}
		timer := time.NewTimer(waitFor)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}
