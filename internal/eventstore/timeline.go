package eventstore

func (s *Store) Timeline(caseID string) ([]TimelineItem, error) {
	events, err := s.Load(caseID)
	if err != nil {
		return nil, err
	}
	out := make([]TimelineItem, 0, len(events))
	for _, e := range events {
		out = append(out, TimelineItem{Revision: e.Revision, Type: e.Type, OccurredAt: e.OccurredAt, Digest: e.Digest, PreviousDigest: e.PreviousDigest, Data: append([]byte(nil), e.Data...)})
	}
	return out, nil
}

func (s *Store) ChainHead(caseID string) (string, uint64, error) {
	integrity, err := s.Integrity(caseID)
	if err != nil {
		return "", 0, err
	}
	return integrity.ChainHead, integrity.Revision, nil
}
