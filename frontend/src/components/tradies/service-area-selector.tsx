import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { ServiceArea } from "@/lib/api/tradies";

interface ServiceAreaSelectorProps {
  value: ServiceArea[];
  onChange: (value: ServiceArea[]) => void;
  error?: string;
}

export function ServiceAreaSelector({
  value,
  onChange,
  error,
}: ServiceAreaSelectorProps) {
  const addArea = () => {
    onChange([...value, { city: "", postcode: "" }]);
  };

  const removeArea = (index: number) => {
    onChange(value.filter((_, currentIndex) => currentIndex !== index));
  };

  const updateArea = (index: number, key: "city" | "postcode", next: string) => {
    const updated = [...value];
    updated[index] = { ...updated[index], [key]: next };
    onChange(updated);
  };

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <p className="text-sm font-medium">Service Areas</p>
        <Button type="button" variant="outline" onClick={addArea}>
          Add area
        </Button>
      </div>

      <div className="space-y-3">
        {value.map((area, index) => (
          <div key={`${area.city}-${area.postcode}-${index}`} className="space-y-2 rounded-md border border-border p-3">
            <div className="grid gap-2 sm:grid-cols-2">
              <Input
                placeholder="City"
                value={area.city}
                onChange={(event) => updateArea(index, "city", event.target.value)}
              />
              <Input
                placeholder="Postcode"
                value={area.postcode}
                onChange={(event) => updateArea(index, "postcode", event.target.value)}
              />
            </div>
            <Button type="button" variant="outline" onClick={() => removeArea(index)}>
              Remove
            </Button>
          </div>
        ))}
      </div>

      {error ? <p className="text-xs text-destructive">{error}</p> : null}
    </div>
  );
}
