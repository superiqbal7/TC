export interface LocationSuggestion {
  suburb: string;
  state: string;
  postcode: string;
  label: string;
  value: string;
}

export interface LocationSearchProvider {
  search: (query: string, limit?: number) => Promise<LocationSuggestion[]> | LocationSuggestion[];
}
