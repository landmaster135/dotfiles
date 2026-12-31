use super::*;

#[test]
fn reads_utf8_and_rejects_invalid_bytes() {
  assert_eq!(
    read_from(&b"{\"version\":1}"[..]).unwrap(),
    "{\"version\":1}"
  );
  assert_eq!(
    read_from(&[0xff][..]).unwrap_err().kind(),
    io::ErrorKind::InvalidData
  );
}
