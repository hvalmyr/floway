package model

// CertificateTextBlock stores a requested font scale and relative position
// within its own safe region. Coordinates range from 0 to 1000.
type CertificateTextBlock struct {
	Scale int `json:"scale"`
	X     int `json:"x"`
	Y     int `json:"y"`
}

// GiftCertificateLayout version zero retains the original PDF renderer.
// Version one uses independent, bounded text regions.
type GiftCertificateLayout struct {
	Version   int                  `json:"version"`
	Recipient CertificateTextBlock `json:"recipient"`
	Kind      CertificateTextBlock `json:"kind"`
	Value     CertificateTextBlock `json:"value"`
	Date      CertificateTextBlock `json:"date"`
	Number    CertificateTextBlock `json:"number"`
}

func DefaultGiftCertificateLayout() GiftCertificateLayout {
	block := CertificateTextBlock{Scale: 100, Y: 500}
	right := block
	right.X = 1000
	return GiftCertificateLayout{
		Version: 1, Recipient: block, Kind: block, Value: block, Date: right, Number: block,
	}
}

func (l GiftCertificateLayout) Valid() bool {
	if l.Version == 0 {
		return true
	}
	if l.Version != 1 {
		return false
	}
	for _, b := range []CertificateTextBlock{l.Recipient, l.Kind, l.Value, l.Date, l.Number} {
		if b.Scale < 40 || b.Scale > 150 || b.X < 0 || b.X > 1000 || b.Y < 0 || b.Y > 1000 {
			return false
		}
	}
	return true
}
