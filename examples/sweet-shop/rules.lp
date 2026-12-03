1 { treat(B) : base(B) } 1.
1 { add(T) : topping(T) } 2.
:- treat(B), add(T), not allowed(B,T).
:- add(A), add(B), forbidden_pair(A,B).
:- treat(B), requested(B2), B != B2.
#show treat/1.
#show add/1.
