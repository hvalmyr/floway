package certpdf

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"floway-backend/internal/model"
)

func TestEditorLayoutIndependentBlocks(t *testing.T) {
	cert := model.GiftCertificate{
		Number:    "#24122601",
		Kind:      model.GiftCertificateKindCourse,
		Value:     "Основы флористики",
		Recipient: "Анастасии Александровой",
		Layout:    model.DefaultGiftCertificateLayout(),
	}
	date := FormatDate(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	before, err := BuildEditorLayout(cert, date)
	require.NoError(t, err)
	require.False(t, before.Overflow)
	require.Len(t, before.Blocks, 5)
	cert.Layout.Recipient.Scale = 45
	cert.Layout.Recipient.X = 1000
	after, err := BuildEditorLayout(cert, date)
	require.NoError(t, err)
	require.False(t, after.Overflow)
	assert.Equal(t, before.Blocks[:4], after.Blocks[:4])
	assert.Less(t, after.Blocks[4].Size, before.Blocks[4].Size)
	for _, b := range after.Blocks {
		assert.GreaterOrEqual(t, b.X, b.Region.X)
		assert.GreaterOrEqual(t, b.Y, b.Region.Y)
		assert.LessOrEqual(t, b.X+b.W, b.Region.X+b.Region.W+0.001)
		assert.LessOrEqual(t, b.Y+b.H, b.Region.Y+b.Region.H+0.001)
	}
	pdf, err := Render(cert, date, false)
	require.NoError(t, err)
	require.True(t, len(pdf) > 4)
	assert.Equal(t, "%PDF", string(pdf[:4]))
}

func TestEditorLayoutAnyMasterclass(t *testing.T) {
	cert := model.GiftCertificate{
		Kind:      model.GiftCertificateKindAnyMasterclass,
		Recipient: "Марии\nПетровой",
		Layout:    model.DefaultGiftCertificateLayout(),
	}
	layout, err := BuildEditorLayout(cert, "24 декабря 2026")
	require.NoError(t, err)
	require.False(t, layout.Overflow)
	require.Len(t, layout.Blocks, 4)
	assert.Equal(t, "recipient", layout.Blocks[3].Key)
	assert.Len(t, layout.Blocks[3].Lines, 2)
}
