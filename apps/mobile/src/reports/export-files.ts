import { Directory, File, Paths } from "expo-file-system";

/** Plaintext report exports live in their own cache subfolder so they can be
 * removed without touching any other cached file. */
function exportDirectory(): Directory {
  return new Directory(Paths.cache, "exports");
}

/**
 * Deletes every previously exported report file. The CSV is a decrypted copy
 * of tenant sales taken out of the SQLCipher database, so it must not outlive
 * the share it was created for, a logout, or a switch to another business.
 * Best effort: a failure here must never block logout or a context switch.
 */
export function clearExportedReportFiles(): void {
  try {
    const directory = exportDirectory();
    if (directory.exists) directory.delete();
  } catch {
    // The OS clears the cache directory eventually; never surface this.
  }
}

/** Returns a fresh file for a new export after removing older exports. */
export function createExportFile(name: string): File {
  clearExportedReportFiles();
  const directory = exportDirectory();
  directory.create({ intermediates: true, idempotent: true });
  const file = new File(directory, name);
  file.create({ overwrite: true });
  return file;
}
