program konversiBerat
kamus
    kg : real
    gram, ons, pon : real

procedure hitungKonversi(in beratKg : real, in/out g, o, p : real)
{I.S. beratKg terdefinisi dalam satuan kilogram (real)
 F.S. g, o, dan p berisi hasil konversi ke gram, ons, dan pon sesuai rumus}
algoritma
    g <- beratKg * 1000
    o <- g / 100
    p <- g / 500
endprocedure

algoritma
    input(kg)
    hitungKonversi(kg, gram, ons, pon)
    output(gram, "g ", ons, " ons ", pon, " pon")
endprogram