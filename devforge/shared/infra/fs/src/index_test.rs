use super::*;

#[test]
fn classifies_types_without_following_links() {
  for (flags, expected) in [
    ((true, true, true), EntryKind::Symlink),
    ((false, true, false), EntryKind::File),
    ((false, false, true), EntryKind::Directory),
    ((false, false, false), EntryKind::Other),
  ] {
    assert_eq!(classify(flags.0, flags.1, flags.2), expected);
  }
}
