package ds18b20

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	data := "b1 01 4b 46 7f ff 0c 10 d8 : crc=d8 YES\nb1 01 4b 46 7f ff 0c 10 d8 t=27062"

	v, err := parse(data)
	assert.NoError(t, err)
	assert.Equal(t, float64(27.062), v)

	datanl := "b1 01 4b 46 7f ff 0c 10 d8 : crc=d8 YES\nb1 01 4b 46 7f ff 0c 10 d8 t=27062\n"
	v, err = parse(datanl)
	assert.NoError(t, err)
	assert.Equal(t, float64(27.062), v)

	_, err = parse("b1 01 4b 46 7f ff 0c 10 d8 : crc=14 NO")
	assert.ErrorIs(t, err, ErrCrcFailed)

	_, err = parse("nonsense")
	assert.ErrorIs(t, err, ErrParseError)
}
