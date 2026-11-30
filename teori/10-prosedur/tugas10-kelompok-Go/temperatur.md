Prosedur konversiSuhu(IN c : real)
    r <- (4.0 / 5.0) * c
    f <- (9.0 / 5.0) * c + 32.0
    k <- c + 273.15
    OUTPUT r, "R ", f, "F ", k, "K"
End prosedur

Algoritma KonversiTemperatur
DEKLARASI
    c : real

Algoritma
    INPUT c
    CALL konversiSuhu(c)
Eend algoritma