type larikInt < array [1..128] of integer >

procedure isiLarik(in/out T : larikInt, in n : integer)
kamus
    i : integer
algoritma
    for i <- 1 to n do
        input(T[i])
    endfor
endprocedure

procedure balikLarik(in/out T : larikInt, in n : integer)
kamus
    i, temp : integer
algoritma
    for i <- 1 to (n div 2) do
        temp <- T[i]
        T[i] <- T[n - i + 1]
        T[n - i + 1] <- temp
    endfor
endprocedure

function isZigzag(T : larikInt, n : integer) -> boolean
kamus
    i : integer
algoritma
    for i <- 2 to (n - 1) do
        if ((T[i] - T[i - 1]) * (T[i + 1] - T[i]) >= 0) then
            return false
        endif
    endfor
    return true
endfunction

program ujiZigzag
kamus
    A : larikInt
    n, i : integer
algoritma
    input(n)
    isiLarik(A, n)
    output(isZigzag(A, n))
    balikLarik(A, n)
    for i <- 1 to n do
        output(A[i], " ")
    endfor
    output(isZigzag(A, n))
endprogram