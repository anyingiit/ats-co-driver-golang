package tiles

import "encoding/binary"

// CountFeatures decodes enough of the MVT protobuf to count features across all
// layers (test/debug helper; mirrors REQ-UIAPI tile contract checks).
//
// Tiles carry up to three layers (areas/roads/pois), so counting only the first
// layer under-reported the geometry.
func CountFeatures(tile []byte) int {
	total := 0
	for _, layer := range decodeFields(tile, 3) {
		total += len(decodeFields(layer, 2))
	}
	return total
}

// LayerNames returns every layer name in the tile (test helper).
func LayerNames(tile []byte) []string {
	layers := decodeFields(tile, 3)
	out := make([]string, 0, len(layers))
	for _, layer := range layers {
		for _, f := range decodeFieldsWithKey(layer) {
			if f.key == 1 {
				out = append(out, string(f.val))
			}
		}
	}
	return out
}

// LayerName returns the first layer name (test helper).
func LayerName(tile []byte) string {
	layers := decodeFields(tile, 3)
	if len(layers) == 0 {
		return ""
	}
	fields := decodeFieldsWithKey(layers[0])
	for _, f := range fields {
		if f.key == 1 {
			return string(f.val)
		}
	}
	return ""
}

// LayerExtent returns the layer extent (default 0).
func LayerExtent(tile []byte) int {
	layers := decodeFields(tile, 3)
	if len(layers) == 0 {
		return 0
	}
	fields := decodeFieldsWithKey(layers[0])
	for _, f := range fields {
		if f.key == 5 {
			v, _ := binary.Uvarint(f.val)
			return int(v)
		}
	}
	return 0
}

type field struct {
	key int
	val []byte
}

func decodeFieldsWithKey(msg []byte) []field {
	out := []field{}
	for len(msg) > 0 {
		tag, n := binary.Uvarint(msg)
		if n <= 0 {
			break
		}
		msg = msg[n:]
		key := int(tag >> 3)
		wt := int(tag & 7)
		switch wt {
		case 0:
			_, n := binary.Uvarint(msg)
			if n <= 0 {
				return out
			}
			out = append(out, field{key: key, val: msg[:n]})
			msg = msg[n:]
		case 2:
			length, n := binary.Uvarint(msg)
			if n <= 0 || int(length) > len(msg[n:]) {
				return out
			}
			msg = msg[n:]
			out = append(out, field{key: key, val: msg[:length]})
			msg = msg[length:]
		case 1:
			if len(msg) < 8 {
				return out
			}
			msg = msg[8:]
		case 5:
			if len(msg) < 4 {
				return out
			}
			msg = msg[4:]
		default:
			return out
		}
	}
	return out
}

func decodeFields(msg []byte, want int) [][]byte {
	out := [][]byte{}
	for _, f := range decodeFieldsWithKey(msg) {
		if f.key == want {
			out = append(out, f.val)
		}
	}
	return out
}
