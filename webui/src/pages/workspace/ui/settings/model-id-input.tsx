// Purpose: Keep editable model identifiers distinct from committed Typeahead selections.
// Pattern: Controlled form adapter over a public Astryx input.
// Usage: ModelFields keys this adapter by connection and restored default to reset its query lifetime.
// Related: webui/src/pages/workspace/ui/settings/model-fields.tsx, webui/e2e/settings/model-selection.cross.spec.ts.
import { Typeahead, type TypeaheadProps } from '@astryxdesign/core/Typeahead';
import { useRef, useState } from 'react';

type ModelItem = { id: string; label: string; search: string };
type Props = Pick<
  TypeaheadProps<ModelItem>,
  'ref' | 'label' | 'searchSource' | 'onBlur' | 'isDisabled' | 'status' | 'description'
> & {
  value: string;
  onChange: (value: string) => void;
  onSelect: (id: string) => Promise<void>;
};

export function ModelIdInput({ value, onChange, onSelect, ...field }: Props) {
  const [editing, setEditing] = useState(false);
  const selectionClearsQuery = useRef(false);
  return (
    <Typeahead
      {...field}
      isRequired
      hasEntriesOnFocus
      value={!editing && value ? { id: value, label: value, search: value.toLowerCase() } : null}
      onChange={async (item) => {
        selectionClearsQuery.current = item !== null;
        setEditing(false);
        onChange(item?.id ?? '');
        if (item) await onSelect(item.id);
      }}
      onChangeQuery={(query) => {
        // A committed choice clears the widget's query, not the form value.
        const reset = selectionClearsQuery.current && query === '';
        selectionClearsQuery.current = false;
        if (!reset) {
          setEditing(true);
          onChange(query);
        }
      }}
    />
  );
}
