// Purpose: Parse navigable POSIX directory ancestors without conflating labels with server paths.
// Pattern: Pure file-navigation projection.
// Usage: The directory listing and folder tree navigate the same server paths.
// Related: webui/src/pages/workspace/ui/files/directory-breadcrumbs.tsx, webui/src/pages/workspace/ui/files/folder-dialog.tsx.
export function parentDirectory(path: string) {
  const current = path.replace(/\/+$/, '');
  if (!current || current === '.') return undefined;
  const slash = current.lastIndexOf('/');
  return slash < 0 ? '.' : current.slice(0, slash) || '/';
}

export function directoryTrail(path: string) {
  const result: { label: string; path: string }[] = [];
  const parts = path.split('/');
  let prefix = '';
  const absolute = path.startsWith('/');
  for (const label of parts) {
    if (!label || label === '.') continue;
    prefix = prefix ? `${prefix}/${label}` : `${absolute ? '/' : ''}${label}`;
    result.push({ label, path: prefix });
  }
  return result;
}
