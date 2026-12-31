use std::path::{Path, PathBuf};

use forge_infra_fs::{DirectoryReader, EntryKind};
use webui_dir_inspect_core::{Entry, FileSystem, Kind};

pub struct FsAdapter<'a> {
  pub root: PathBuf,
  pub reader: &'a dyn DirectoryReader,
}

impl FileSystem for FsAdapter<'_> {
  fn list(&self, path: &str) -> Result<Vec<Entry>, String> {
    let full = self.root.join(Path::new(path));
    let entries = self
      .reader
      .read_directory(&full)
      .map_err(|error| format!("{}: {error}", full.display()))?;
    entries
      .into_iter()
      .map(|entry| {
        let name = entry
          .name
          .into_string()
          .map_err(|name| format!("{}: non-UTF-8 entry name: {:?}", full.display(), name))?;
        let kind = match entry.kind {
          EntryKind::File => Kind::File,
          EntryKind::Directory => Kind::Directory,
          EntryKind::Symlink | EntryKind::Other => Kind::Other,
        };
        Ok(Entry { name, kind })
      })
      .collect()
  }
}

#[cfg(test)]
#[path = "fs_adapter_test.rs"]
mod tests;
