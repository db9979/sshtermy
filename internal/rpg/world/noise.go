package world

// Rauschen in Festkomma (16.16). Fließkomma darf der Go-Compiler auf
// manchen Rechnern (arm64) zu FMA verschmelzen; dann sähe dieselbe Welt
// auf dem Mac anders aus als unter Windows. Mit ganzen Zahlen ist jedes
// Feld auf jedem Rechner gleich, auch nach dem Sync.

const one = 1 << 16 // 1.0 in Festkomma

// hash01: Pseudozufall 0 … 65535 für eine Gitterecke.
func hash01(seed uint64, x, y int64) int64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2147483647 + uint32(seed>>32)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	return int64((n ^ (n >> 16)) & 0xffff)
}

// smooth: 3t² − 2t³ in Festkomma.
func smooth(t int64) int64 { return t * t >> 16 * (3*one - 2*t) >> 16 }

func floorDiv(a int64) (int64, int64) {
	i := a >> 16 // arithmetische Verschiebung = abrunden, auch negativ
	return i, a - i<<16
}

// vnoise: Wertrauschen an (x, y) in Festkomma, Ergebnis 0 … 65535.
func vnoise(seed uint64, x, y int64) int64 {
	ix, fx := floorDiv(x)
	iy, fy := floorDiv(y)
	fx, fy = smooth(fx), smooth(fy)
	a := hash01(seed, ix, iy)*(one-fx) + hash01(seed, ix+1, iy)*fx
	b := hash01(seed, ix, iy+1)*(one-fx) + hash01(seed, ix+1, iy+1)*fx
	a >>= 16
	b >>= 16
	return (a*(one-fy) + b*fy) >> 16
}

// fbm: fünf Oktaven, Ergebnis 0 … 65535.
func fbm(seed uint64, x, y int64) int64 {
	var sum, total int64
	amp := int64(one)
	for i := range uint64(5) {
		sum += amp * vnoise(seed+i*0x9e3779b97f4a7c15, x, y) >> 16
		total += amp
		amp >>= 1
		x = x * 133038 >> 16 // ×2,03: Oktaven liegen nicht genau aufeinander
		y = y * 133038 >> 16
	}
	return sum * one / total
}
