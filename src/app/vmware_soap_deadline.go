package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// vSphere call limits (2026-11-29, owner on 3.3.15: a plan round of
// MATCHC-DC01 failed with `Post "https://<vcenter>/sdk": context deadline
// exceeded (Client.Timeout exceeded while awaiting headers)` while the ESXi
// host running vCenter was short of memory).
//
// Every vSphere call had one 2-minute limit (http.Client.Timeout). Waiting
// for a task (task.Wait, WaitForResult) is a WaitForUpdatesEx long poll
// that govmomi sends without MaxWaitSeconds, so vCenter answers only when
// the task changes: a snapshot that shows no progress for two minutes on a
// busy host failed the round although the task was still running. Such
// waits now get vmSOAPWaitLimit; every other call keeps vmSOAPCallLimit.

const (
	vmSOAPCallLimit = 2 * time.Minute
	// vmSOAPWaitLimit is how long one long poll may go without vCenter
	// reporting any change to what it waits for.
	vmSOAPWaitLimit = 30 * time.Minute
)

// vmSOAPDeadline is an http.RoundTripper that limits each vSphere call
// (request, headers and body) by what it is.
type vmSOAPDeadline struct {
	next http.RoundTripper
	call time.Duration
	wait time.Duration
}

// vmSOAPLongPoll says whether a SOAP request body is a property collector
// long poll.
func vmSOAPLongPoll(body []byte) bool {
	return bytes.Contains(body, []byte("<WaitForUpdatesEx")) || bytes.Contains(body, []byte("<WaitForUpdates>")) || bytes.Contains(body, []byte("<WaitForUpdates "))
}

func (d *vmSOAPDeadline) RoundTrip(request *http.Request) (*http.Response, error) {
	limit := d.call
	if request.Body != nil && request.Body != http.NoBody {
		body, err := io.ReadAll(request.Body)
		request.Body.Close()
		if err != nil {
			return nil, err
		}
		if vmSOAPLongPoll(body) {
			limit = d.wait
		}
		request = request.Clone(request.Context())
		request.Body = io.NopCloser(bytes.NewReader(body))
		request.ContentLength = int64(len(body))
		request.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }
	}
	if limit <= 0 {
		return d.next.RoundTrip(request)
	}
	ctx, cancel := context.WithTimeout(request.Context(), limit)
	response, err := d.next.RoundTrip(request.WithContext(ctx))
	if err != nil {
		cancel()
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &vmSOAPTimeoutError{limit: limit, err: err}
		}
		return nil, err
	}
	response.Body = &vmSOAPBody{ReadCloser: response.Body, cancel: cancel}
	return response, nil
}

// vmSOAPBody ends the call's limit when the body is closed.
type vmSOAPBody struct {
	io.ReadCloser
	once   sync.Once
	cancel context.CancelFunc
}

func (b *vmSOAPBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.cancel)
	return err
}

// vmSOAPTimeoutError says that vCenter or ESXi did not answer in time.
type vmSOAPTimeoutError struct {
	limit time.Duration
	err   error
}

func (e *vmSOAPTimeoutError) Error() string {
	return "vCenter or ESXi did not answer within " + e.limit.String() + " (" + e.err.Error() + ")"
}

func (e *vmSOAPTimeoutError) Unwrap() error { return e.err }

// Timeout lets callers that check net.Error see a timeout.
func (e *vmSOAPTimeoutError) Timeout() bool { return true }
