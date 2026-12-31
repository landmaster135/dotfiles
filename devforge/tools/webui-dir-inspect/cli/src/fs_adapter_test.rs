use super::*;
use std::io;

struct Reader {
  fail: bool,
}

impl DirectoryReader for Reader {
  fn read_directory(&self, path: &Path) -> io::Result<Vec<forge_infra_fs::Entry>> {
    assert_eq!(path, Path::new("root/sub"));
    if self.fail {
      return Err(io::Error::other("failed"));
    }
    Ok(
      [
        EntryKind::File,
        EntryKind::Directory,
        EntryKind::Symlink,
        EntryKind::Other,
      ]
      .into_iter()
      .map(|kind| forge_infra_fs::Entry {
        name: "x".into(),
        kind,
      })
      .collect(),
    )
  }
}

#[test]
fn translates_entries_and_errors() {
  let reader = Reader { fail: false };
  let fs = FsAdapter {
    root: "root".into(),
    reader: &reader,
  };
  let entries = fs.list("sub").unwrap();
  assert!(matches!(entries[0].kind, Kind::File));
  assert!(matches!(entries[1].kind, Kind::Directory));
  assert!(matches!(entries[2].kind, Kind::Other));
  assert!(matches!(entries[3].kind, Kind::Other));
  let reader = Reader { fail: true };
  let fs = FsAdapter {
    root: "root".into(),
    reader: &reader,
  };
  assert!(fs.list("sub").unwrap_err().contains("root/sub: failed"));
}
