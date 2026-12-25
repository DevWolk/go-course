Diffie-Hellman key exchange.

Alice and Bob use Diffie-Hellman key exchange to share secrets.
They start with prime numbers, pick private keys, generate and share public keys, and then generate a shared secret key.

## Step 0

The test program supplies prime numbers p and g.

## Step 1

Alice picks a private key, a, greater than 1 and less than p.
Bob does the same to pick a private key b.

## Step 2

Alice calculates a public key A.

    A = gᵃ mod p

Using the same p and g, Bob similarly calculates a public key B from his private key b.

## Step 3

Alice and Bob exchange public keys.
Alice calculates secret key s.

    s = Bᵃ mod p

Bob calculates

    s = Aᵇ mod p

The calculations produce the same result!
Alice and Bob now share secret s.

## Implementation

The numbers in a real key exchange do not fit in an `int`, so the functions use [`*big.Int`](https://pkg.go.dev/math/big#Int) from `math/big`: an integer of any size, with methods in place of the operators.

A private key must not be predictable. Take the random number from [`crypto/rand`](https://pkg.go.dev/crypto/rand), not from the pseudorandom `math/rand/v2`.

## Names the tests use

The test files are part of the same package and already declare `_one`, `mph`. Give your own declarations other names, or the tests do not build.
