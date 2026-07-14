import type { Category } from "@/lib/api/categories";

interface CategorySelectorProps {
  options: Category[];
  value: number[];
  onChange: (value: number[]) => void;
  error?: string;
}

export function CategorySelector({
  options,
  value,
  onChange,
  error,
}: CategorySelectorProps) {
  const toggleCategory = (categoryId: number) => {
    if (value.includes(categoryId)) {
      onChange(value.filter((id) => id !== categoryId));
      return;
    }

    onChange([...value, categoryId]);
  };

  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">Service Categories</p>
      <div className="grid gap-2 sm:grid-cols-2">
        {options.map((category) => (
          <label
            key={category.id}
            className="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-sm"
          >
            <input
              type="checkbox"
              checked={value.includes(category.id)}
              onChange={() => toggleCategory(category.id)}
            />
            <span>{category.name}</span>
          </label>
        ))}
      </div>
      {error ? <p className="text-xs text-destructive">{error}</p> : null}
    </div>
  );
}
