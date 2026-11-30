type titik < x, y : real >

function tengah(P1, P2 : titik) -> titik
kamus
    res : titik
algoritma
    res.x <- (P1.x + P2.x) / 2
    res.y <- (P1.y + P2.y) / 2
    return res
endfunction

program titikTengah
kamus
    A, B : titik
algoritma
    input(A.x, A.y, B.x, B.y)
    output(tengah(A, B).x, " ", tengah(A, B).y)
endprogram