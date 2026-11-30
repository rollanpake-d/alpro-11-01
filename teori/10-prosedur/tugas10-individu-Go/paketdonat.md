procedure kemasDonat(in total : integer, in/out p12, p6, p1 : integer)
algoritma
    p12 <- total div 12
    p6  <- (total mod 12) div 6
    p1  <- (total mod 12) mod 6
endprocedure