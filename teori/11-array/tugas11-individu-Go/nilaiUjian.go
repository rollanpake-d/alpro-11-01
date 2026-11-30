type tabNilai < array [1..100] of integer >

procedure inputData(in/out t : tabNilai, in/out n : integer)
kamus
    x : integer
algoritma
    n <- 0
    input(x)
    while (x >= 0) do
        n <- n + 1
        t[n] <- x
        input(x)
    endwhile
endprocedure

function tertinggi(t : tabNilai, n : integer) -> integer
kamus
    i, maks : integer
algoritma
    maks <- t[1]
    for i <- 2 to n do
        if (t[i] > maks) then
            maks <- t[i]
        endif
    endfor
    return maks
endfunction

program NilaiUjian
kamus
    A, B : tabNilai
    nA, nB : integer
algoritma
    inputData(A, nA)
    inputData(B, nB)
    output(tertinggi(A, nA))
    output(tertinggi(B, nB))
endprogram