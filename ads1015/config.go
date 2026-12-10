package ads1015

type Config struct {
	value        uint16
	size, offset uint8
}

func (c Config) val() uint16 {
	return c.value << uint16(c.offset)
}

func (c Config) mask() uint16 {
	var v uint16
	for i := range c.size {
		v |= (1 << (i + c.offset))
	}
	return v
}

func mergeConfigs(cc ...Config) (v uint16, mask uint16) {
	for _, c := range cc {
		v |= c.val()
		mask |= c.mask()
	}
	return
}
