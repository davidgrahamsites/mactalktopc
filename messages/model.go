// Package messages owns the thread model and the reliable outbox for a single pair.
package messages

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"

	"edges/parcels"
)

type Post struct {
	ID, Thread, Title, Creator, Author, Text, Reply string
	At                                              int64
	Clock                                           uint64
	File                                            *parcels.Offer
}

type Record struct {
	Post
	Delivered, Read bool
}
type Row struct {
	Record
	Status parcels.Status
}
type Snapshot struct {
	Mac, Ready, Online           bool
	Generation, Notice, Revision string
	Unread                       int
	Posts                        []Row
}
type Command struct {
	Action, Generation, ID, Thread, Title, Text, Reply string
	Attach                                             bool
}
type Ack struct{ ID, Thread, Author string }
type Frame struct {
	Canceled   bool `json:",omitempty"`
	Generation string
	Post       *Post          `json:",omitempty"`
	Ack        *Ack           `json:",omitempty"`
	Parcel     *parcels.Frame `json:",omitempty"`
}

func ValidID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// Use both random per-pair contributions. A new approval cannot reopen a former outbox.
func Generation(mac bool, local, remote string) string {
	if !ValidID(local) || !ValidID(remote) {
		return ""
	}
	if !mac {
		local, remote = remote, local
	}
	sum := sha256.Sum256([]byte("Glidepair Messages 1/" + local + "/" + remote))
	return hex.EncodeToString(sum[:16])
}
func (p Post) valid() bool {
	return ValidID(p.ID) && ValidID(p.Thread) && p.ID != p.Reply && (p.Reply == "" || ValidID(p.Reply)) &&
		(p.Author == "Mac" || p.Author == "Windows") && (p.Creator == "Mac" || p.Creator == "Windows") &&
		p.Title != "" && p.Title == strings.TrimSpace(p.Title) && utf8.RuneCountInString(p.Title) <= 48 &&
		!strings.ContainsAny(p.Title, "\r\n\x00") && p.At > 0 && p.At < 8640000000000000 && p.Clock > 0 && p.Clock < 1<<60 &&
		len(p.Text) <= 8192 && (strings.TrimSpace(p.Text) != "" || p.File != nil) && (p.File == nil || p.File.Valid())
}

func (b *book) check(p Post, local bool) error {
	if !p.valid() {
		return errors.New("check the thread title, text and file size")
	}
	if thread, ok := b.threads[p.Thread]; ok {
		if thread.Title != p.Title || thread.Creator != p.Creator {
			return errors.New("thread changed")
		}
	} else if local && p.Author != p.Creator {
		return errors.New("unknown thread")
	}
	if p.Reply != "" {
		parent, ok := b.byID[p.Reply]
		if (ok && parent.Thread != p.Thread) || (!ok && local) {
			return errors.New("reply belongs to another thread")
		}
	}
	return nil
}
