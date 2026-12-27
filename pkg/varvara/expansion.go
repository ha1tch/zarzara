// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package varvara

// banks is the number of 64 KiB memory banks. Bank 0 is the CPU's memory.
const banks = 16

// bank returns the memory of bank n, or nil if there is no such bank.
func (m *Machine) bank(n int) []byte {
	switch {
	case n == 0:
		return m.CPU.Ram[:]
	case n >= banks:
		return nil
	case m.extra[n] == nil:
		m.extra[n] = make([]byte, 0x10000)
	}
	return m.extra[n]
}

// expand runs the System/expansion operation whose record is at addr.
// Operations stop at the end of a bank.
func (m *Machine) expand(addr uint16) {
	word := func(i uint16) int {
		return int(m.CPU.Ram[addr+i])<<8 | int(m.CPU.Ram[addr+i+1])
	}
	op, length := m.CPU.Ram[addr], word(1)
	switch op {
	case 0x00: // fill: bank, addr, value
		if b := m.bank(word(3)); b != nil {
			a, v := word(5), m.CPU.Ram[addr+7]
			for i := a; i < min(a+length, 0x10000); i++ {
				b[i] = v
			}
		}
	case 0x01, 0x02: // cpyl, cpyr: src bank, src addr, dst bank, dst addr
		src, dst := m.bank(word(3)), m.bank(word(7))
		if src == nil || dst == nil {
			return
		}
		s, d := word(5), word(9)
		n := min(length, 0x10000-s, 0x10000-d)
		for k := range n {
			i := k
			if op == 0x02 {
				i = n - 1 - k
			}
			dst[d+i] = src[s+i]
		}
	}
}
