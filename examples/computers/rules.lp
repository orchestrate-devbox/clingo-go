1 { chosen(C) : cpu(C,_) } 1.
1 { chosen(B) : board(B,_,_) } 1.
1 { chosen(M) : memory(M,_) } 1.
1 { chosen(G) : graphics(G) } 1.
:- chosen(C), chosen(B), cpu(C,S), board(B,T,_), S != T.
:- chosen(B), chosen(M), board(B,_,D), memory(M,E), D != E.
:- chosen(C), requires_dedicated(C), not chosen(dedicated).
total(T) :- T = #sum { P,I : chosen(I), price(I,P) }.
:- total(T), budget(B), T > B.
#show chosen/1.
#show total/1.
