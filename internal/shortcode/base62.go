package shortcode

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func Encode(value int64) string {
	if value == 0 {
		return string(alphabet[0])
	}

	result := make([]byte, 0)

	for value > 0 {
		remainder := value % 62
		result = append([]byte{alphabet[remainder]}, result...)
		value = value / 62
	}

	return string(result)
}
