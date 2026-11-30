// ini dari hasil generate AI

type buku < kode, judul, penerbit : string, tahun : integer >
type tabBuku < array [1..500] of buku >

procedure tambahBuku(in/out T : tabBuku, in/out N : integer)
algoritma
    if (N >= 500) then
        output("data penuh")
    else
        N <- N + 1
        input(T[N].kode, T[N].judul, T[N].penerbit, T[N].tahun)
    endif
endprocedure

procedure cetak(in T : tabBuku, in N : integer, in X : string)
kamus
    i : integer
algoritma
    for i <- 1 to N do
        if (T[i].penerbit = X) then
            output("Kode: ", T[i].kode, ", Judul: ", T[i].judul,
                   ", Penerbit: ", T[i].penerbit, ", Tahun: ", T[i].tahun)
        endif
    endfor
endprocedure

program tokoBuku
kamus
    T : tabBuku
    N, i : integer
    X : string
algoritma
    N <- 0
    for i <- 1 to 10 do
        tambahBuku(T, N)
    endfor
    input(X)
    cetak(T, N, X)
endprogram