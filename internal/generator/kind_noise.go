// SPDX-License-Identifier: MIT

package generator

// noiseWidth is how many bytes a line of noise holds at most: the width fold of GNU
// coreutils breaks a line of text at by default, after a word (-w, --width). The longest
// word of the dictionary is 24 letters, so a line always takes its first word. A line is a
// record of noise, so no record comes near the room a document may run over its size.
const noiseWidth = 80

// noiseLine appends a line of noise: words of the dictionary drawn one after another and
// set apart by one space, until a word that would pass the width of a line. The words stand
// in no order and say nothing together.
func (d *draft) noiseLine() {
	word := d.fake.DictionaryWord()
	d.buf = append(d.buf, word...)
	for width := len(word); ; {
		// A word that is not the first takes a space before it.
		word = d.fake.DictionaryWord()
		if width+1+len(word) > noiseWidth {
			break
		}
		d.buf = append(d.buf, ' ')
		d.buf = append(d.buf, word...)
		width += 1 + len(word)
	}
	d.buf = append(d.buf, '\n')
}
