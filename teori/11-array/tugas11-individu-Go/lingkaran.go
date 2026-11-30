type geoCircle < area, circumference : real >
type circle < radius : real, color : string, property : geoCircle >

procedure isiData(in/out lingkaran : circle)
algoritma
    input(lingkaran.radius, lingkaran.color)
endprocedure

procedure hitung(in/out lingkaran : circle)
algoritma
    lingkaran.property.area <- 3.14 * lingkaran.radius * lingkaran.radius
    lingkaran.property.circumference <- 2 * 3.14 * lingkaran.radius
endprocedure

program soalLingkaran
kamus
    c : circle
algoritma
    isiData(c)
    hitung(c)
    output(c.property.area, " ", c.property.circumference)
endprogram