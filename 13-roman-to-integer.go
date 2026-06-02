func romanToInt(s string) int {
    m := map[byte]int{
        'I': 1,
        'V': 5,
        'X': 10,
        'L': 50,
        'C': 100,
        'D': 500,
        'M': 1000,
    }

    var fullAmount int
    var skipNext bool

    for i := len(s) - 1; i >= 0; i-- {

        if skipNext {
            skipNext = false
            continue
        }

        curr := s[i]

        if i > 0 {
            prev := s[i-1]

            if (curr == 'M' || curr == 'D') && prev == 'C' {
                fullAmount += m[curr] - m[prev]
                skipNext = true
                continue
            }

            if (curr == 'C' || curr == 'L') && prev == 'X' {
                fullAmount += m[curr] - m[prev]
                skipNext = true
                continue
            }

            if (curr == 'X' || curr == 'V') && prev == 'I' {
                fullAmount += m[curr] - m[prev]
                skipNext = true
                continue
            }
        }

        fullAmount += m[curr]
    }

    return fullAmount
}