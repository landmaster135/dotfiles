#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
  File,
  Directory,
  Other,
}
#[derive(Debug, Clone)]
pub struct Entry {
  pub name: String,
  pub kind: Kind,
}
pub trait FileSystem {
  fn list(&self, path: &str) -> Result<Vec<Entry>, String>;
}
