Algoritma Median

kamus
   n, i, j, temp : integer
   data          : array [1..n] of real
   median        : real

Sbprogram urutkanData
   for i ← 1 to n-1 do
      for j ← 1 to n-i do
         if data[j] > data[j+1] then
            temp ← data[j]
            data[j] ← data[j+1]
            data[j+1] ← temp
         endif
      endfor
   endfor
endSubProgam

function CariMdian → real
   if n mod 2 = 1 then
      → data[(n+1) div 2]
   else
      → (data[n div 2] + data[n div 2 + 1]) / 2
   endif
endFnction


   input(n)
   for i ← 1 to n do
      input(data[i])
   endfor

   UrutkanData()
   median ← CariMedian()

   output(median)