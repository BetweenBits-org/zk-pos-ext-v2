// Cross-implementation check: feed gnark-crypto's BN254 Poseidon2 constants
// (dumped to a text file) into HorizenLabs' INDEPENDENT Rust permutation, and
// verify it reproduces gnark-crypto's own permutation output on input [1..t].
// Same constants, two independent algorithm implementations (Rust vs Go).
use std::env;
use std::fs;
use std::sync::Arc;

use zkhash::fields::bn256::FpBN256;
use zkhash::fields::utils::from_hex;
use zkhash::poseidon2::poseidon2::Poseidon2;
use zkhash::poseidon2::poseidon2_params::Poseidon2Params;

type S = FpBN256;

fn main() {
    let path = env::args().nth(1).expect("usage: xcheck <file>");
    let text = fs::read_to_string(&path).unwrap();
    let (mut t, mut d, mut rf, mut rp) = (0usize, 0usize, 0usize, 0usize);
    let mut diag: Vec<S> = vec![];
    let mut rc: Vec<Vec<S>> = vec![];
    let mut input: Vec<S> = vec![];
    let mut expect: Vec<S> = vec![];
    for line in text.lines() {
        let mut it = line.split_whitespace();
        match it.next() {
            Some("t") => t = it.next().unwrap().parse().unwrap(),
            Some("d") => d = it.next().unwrap().parse().unwrap(),
            Some("rf") => rf = it.next().unwrap().parse().unwrap(),
            Some("rp") => rp = it.next().unwrap().parse().unwrap(),
            Some("diag") => diag = it.map(from_hex::<S>).collect(),
            Some("rc") => rc.push(it.map(from_hex::<S>).collect()),
            Some("input") => input = it.map(from_hex::<S>).collect(),
            Some("expect") => expect = it.map(from_hex::<S>).collect(),
            _ => {}
        }
    }
    // full internal matrix is unused by permutation(); diag is ignored for t=2,3
    // (Horizen hardcodes the internal matrix there), so a dummy keeps new() happy.
    let mat_internal: Vec<Vec<S>> = vec![];
    let diag_param: Vec<S> = if diag.is_empty() {
        (0..t).map(|_| from_hex::<S>("0x00")).collect()
    } else {
        diag.clone()
    };
    let params = Arc::new(Poseidon2Params::<S>::new(t, d, rf, rp, &diag_param, &mat_internal, &rc));
    let perm = Poseidon2::new(&params);
    let out = perm.permutation(&input);

    assert_eq!(out.len(), t);
    assert_eq!(expect.len(), t);
    let mut ok = true;
    for i in 0..t {
        if out[i] != expect[i] {
            ok = false;
            println!("  LANE {} MISMATCH:\n    horizen={}\n    gnark  ={}", i, out[i], expect[i]);
        }
    }
    if ok {
        println!("MATCH  t={}: Horizen-Rust permutation == gnark-Go, all {} lanes", t, t);
    } else {
        println!("MISMATCH t={}", t);
        std::process::exit(1);
    }
}
