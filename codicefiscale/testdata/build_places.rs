use codicefiscale::sources::{Download, SourceFiles, build_dataset};
fn f(n: &str) -> Vec<u8> { std::fs::read(format!("/home/roberto/code/packages/rust/laravel-codicefiscale/tests/golden/fixtures/{n}")).unwrap() }
fn main() {
    let (a, ic, m, ip) = (f("anpr_comuni_sample.csv"), f("istat_comuni_soppressi_sample.json"), f("tabella_2_statiesteri_sample.xlsx"), f("istat_storico_paesi_esteri_sample.json"));
    let d = "2026-11-16".parse().unwrap();
    let ds = build_dataset(&SourceFiles {
        anpr_comuni: Download { content: &a, downloaded_on: d },
        istat_suppressed_comuni: Download { content: vec![&ic], downloaded_on: d },
        maeci_stati_esteri: Download { content: &m, downloaded_on: d },
        istat_historical_countries: Download { content: &ip, downloaded_on: d },
    }).unwrap();
    ds.save(std::env::args().nth(1).unwrap()).unwrap();
}
