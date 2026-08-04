package bootcamp

func ReverseBits(n byte) byte {
	var bits byte
	for i := 0; i <= 7; i++ {
		bits = (bits << 1) | n&1
		n >>= 1
	}
	return bits
}
