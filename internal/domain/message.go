package domain

type Message struct {
	ID        int64
	Sender    string
	Text      string
	Timestamp int64
}
