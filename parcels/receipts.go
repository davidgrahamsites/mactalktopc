package parcels

import "errors"

// AddCanceled records an offer withdrawn before its post was delivered.
// It never occupies a live slot. A receiver that published first keeps Saved.
func (m *Manager) AddCanceled(id string, o Offer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || !isHex(id, 32) || !o.Valid() {
		return errors.New("invalid canceled attachment")
	}
	r := m.items[id]
	if r == nil {
		r = &record{ID: id, Offer: o, State: "canceled", PreCanceled: true}
		if err := m.commit(r, *r); err != nil {
			return err
		}
		m.items[id] = r
		m.schedule(id)
		m.notify(r)
		return nil
	}
	if r.Out || o != r.Offer {
		return errors.New("conflicting attachment ID")
	}
	defer m.start()
	if next, blocked := m.pending[id]; blocked {
		if err := m.transition(r, next); err != nil {
			return err
		}
	}
	if terminal(r.State) {
		m.notify(r)
		return nil
	}
	return m.cancel(r)
}

func terminal(s string) bool { return s == "saved" || s == "declined" || s == "canceled" }

func (m *Manager) cancel(r *record) error {
	if !r.Out && r.Target != "" && m.linked(r) {
		return m.finish(r, "saved")
	}
	return m.finish(r, "canceled")
}

func (m *Manager) finish(r *record, state string) error {
	next := *r
	next.State = state
	next.Blocks = nil
	next.Error = ""
	next.Ack = false
	if state == "saved" {
		next.Done = r.Offer.Size
	}
	return m.transition(r, next)
}

// A failed journal write freezes this transfer. Keep the intended result in
// memory, expose an error and withhold cleanup and replies until durable.
func (m *Manager) transition(r *record, next record) error {
	if err := m.commit(r, next); err != nil {
		m.stop(r, false)
		m.pending[r.ID] = next
		m.schedule(r.ID)
		return err
	}
	delete(m.pending, r.ID)
	if terminal(r.State) {
		m.stop(r, false)
		m.cleanup(r)
		if !r.Ack {
			m.schedule(r.ID)
			m.notify(r)
		} else if r.Out && m.online {
			m.send(Frame{ID: r.ID, Op: "receipt"}, false)
		}
	}
	return nil
}

// The receiver serializes publication with Cancel. Its committed terminal
// result wins if a user's Cancel crossed a saved receipt.
func (m *Manager) acceptReceipt(r *record, state string) {
	if r.Ack {
		if r.State == state {
			m.send(Frame{ID: r.ID, Op: "receipt"}, false)
		}
		return
	}
	next := *r
	next.State, next.Blocks, next.Error, next.Ack = state, nil, "", true
	if state == "saved" {
		next.Done = r.Offer.Size
	}
	if err := m.transition(r, next); err != nil {
		return
	}
}

func (m *Manager) notify(r *record) {
	if !m.online || r.Ack || !terminal(r.State) {
		return
	}
	if !r.Out {
		m.send(Frame{ID: r.ID, Op: r.State}, false)
	} else if r.State == "canceled" {
		m.send(Frame{ID: r.ID, Op: "cancel"}, false)
	}
}

func (m *Manager) schedule(id string) {
	if !m.scheduled[id] {
		m.notices = append(m.notices, id)
		m.scheduled[id] = true
	}
}

// RetryReceipts services a bounded, rotating set so a large backlog cannot
// starve control frames or later receipts. Offline retries only repair disk.
func (m *Manager) RetryReceipts() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.retryReceipts()
	}
}

func (m *Manager) retryReceipts() {
	for n := min(maxLive, len(m.notices)); n > 0; n-- {
		id := m.notices[0]
		m.notices = m.notices[1:]
		delete(m.scheduled, id)
		r := m.items[id]
		if r == nil {
			continue
		}
		if next, blocked := m.pending[id]; blocked {
			if err := m.transition(r, next); err != nil {
				continue
			}
		} else if terminal(r.State) && !r.Ack {
			m.notify(r)
			m.schedule(id)
		}
	}
}
