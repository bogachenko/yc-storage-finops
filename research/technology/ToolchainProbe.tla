---- MODULE ToolchainProbe ----
EXTENDS Naturals
VARIABLE n
Init == n = 0
Next == IF n < 2 THEN n' = n + 1 ELSE n' = 0
TypeOK == n \in 0..2
====
