package eventstore

func (s *Store) Timeline(caseID string) ([]TimelineItem, error) {
	if err := validCaseID(caseID); err != nil {
		return nil, err
	}
	l := s.lockFor(caseID)
	l.RLock()
	defer l.RUnlock()

	s.timelineMu.RLock()
	cached, ok := s.timelineCache[caseID]
	if ok {
		out := append([]TimelineItem(nil), cached...)
		s.timelineMu.RUnlock()
		return out, nil
	}
	s.timelineMu.RUnlock()

	events, err := s.loadUnlocked(caseID)
	if err != nil {
		return nil, err
	}
	out := make([]TimelineItem, 0, len(events))
	for _, e := range events {
		out = append(out, TimelineItem{Revision: e.Revision, Type: e.Type, OccurredAt: e.OccurredAt, Digest: e.Digest, PreviousDigest: e.PreviousDigest, Data: append([]byte(nil), e.Data...)})
	}
	s.timelineMu.Lock()
	s.timelineCache[caseID] = append([]TimelineItem(nil), out...)
	s.timelineMu.Unlock()
	return append([]TimelineItem(nil), out...), nil
}

func (s *Store) ChainHead(caseID string) (string, uint64, error) {
	integrity, err := s.Integrity(caseID)
	if err != nil {
		return "", 0, err
	}
	return integrity.ChainHead, integrity.Revision, nil
}
