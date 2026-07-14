import type { LocationSearchProvider, LocationSuggestion } from "@/lib/location/types";

interface RawLocation {
  suburb: string;
  state: string;
  postcode: string;
}

const RAW_AU_LOCATIONS: RawLocation[] = [
  { suburb: "Sydney", state: "NSW", postcode: "2000" },
  { suburb: "Haymarket", state: "NSW", postcode: "2000" },
  { suburb: "Surry Hills", state: "NSW", postcode: "2010" },
  { suburb: "Parramatta", state: "NSW", postcode: "2150" },
  { suburb: "Chatswood", state: "NSW", postcode: "2067" },
  { suburb: "Ryde", state: "NSW", postcode: "2112" },
  { suburb: "Blacktown", state: "NSW", postcode: "2148" },
  { suburb: "Penrith", state: "NSW", postcode: "2750" },
  { suburb: "Liverpool", state: "NSW", postcode: "2170" },
  { suburb: "Campbelltown", state: "NSW", postcode: "2560" },
  { suburb: "Wollongong", state: "NSW", postcode: "2500" },
  { suburb: "North Wollongong", state: "NSW", postcode: "2500" },
  { suburb: "Mangerton", state: "NSW", postcode: "2500" },
  { suburb: "West Wollongong", state: "NSW", postcode: "2500" },
  { suburb: "Gwynneville", state: "NSW", postcode: "2500" },
  { suburb: "Keiraville", state: "NSW", postcode: "2500" },
  { suburb: "Mount Keira", state: "NSW", postcode: "2500" },
  { suburb: "Coniston", state: "NSW", postcode: "2500" },
  { suburb: "Figtree", state: "NSW", postcode: "2525" },
  { suburb: "Corrimal", state: "NSW", postcode: "2518" },
  { suburb: "Newcastle", state: "NSW", postcode: "2300" },
  { suburb: "Maitland", state: "NSW", postcode: "2320" },
  { suburb: "Gosford", state: "NSW", postcode: "2250" },
  { suburb: "Canberra", state: "ACT", postcode: "2600" },
  { suburb: "Melbourne", state: "VIC", postcode: "3000" },
  { suburb: "Docklands", state: "VIC", postcode: "3008" },
  { suburb: "Southbank", state: "VIC", postcode: "3006" },
  { suburb: "Richmond", state: "VIC", postcode: "3121" },
  { suburb: "St Kilda", state: "VIC", postcode: "3182" },
  { suburb: "Geelong", state: "VIC", postcode: "3220" },
  { suburb: "Ballarat", state: "VIC", postcode: "3350" },
  { suburb: "Bendigo", state: "VIC", postcode: "3550" },
  { suburb: "Shepparton", state: "VIC", postcode: "3630" },
  { suburb: "Brisbane", state: "QLD", postcode: "4000" },
  { suburb: "Fortitude Valley", state: "QLD", postcode: "4006" },
  { suburb: "South Brisbane", state: "QLD", postcode: "4101" },
  { suburb: "Chermside", state: "QLD", postcode: "4032" },
  { suburb: "Logan Central", state: "QLD", postcode: "4114" },
  { suburb: "Ipswich", state: "QLD", postcode: "4305" },
  { suburb: "Gold Coast", state: "QLD", postcode: "4217" },
  { suburb: "Surfers Paradise", state: "QLD", postcode: "4217" },
  { suburb: "Cairns", state: "QLD", postcode: "4870" },
  { suburb: "Townsville", state: "QLD", postcode: "4810" },
  { suburb: "Toowoomba", state: "QLD", postcode: "4350" },
  { suburb: "Perth", state: "WA", postcode: "6000" },
  { suburb: "Fremantle", state: "WA", postcode: "6160" },
  { suburb: "Joondalup", state: "WA", postcode: "6027" },
  { suburb: "Midland", state: "WA", postcode: "6056" },
  { suburb: "Bunbury", state: "WA", postcode: "6230" },
  { suburb: "Adelaide", state: "SA", postcode: "5000" },
  { suburb: "Glenelg", state: "SA", postcode: "5045" },
  { suburb: "Mawson Lakes", state: "SA", postcode: "5095" },
  { suburb: "Mount Gambier", state: "SA", postcode: "5290" },
  { suburb: "Hobart", state: "TAS", postcode: "7000" },
  { suburb: "Launceston", state: "TAS", postcode: "7250" },
  { suburb: "Darwin", state: "NT", postcode: "0800" },
  { suburb: "Palmerston", state: "NT", postcode: "0830" },
];

const LOCATIONS: LocationSuggestion[] = RAW_AU_LOCATIONS.map((item) => {
  const label = `${item.suburb}, ${item.state} ${item.postcode}`;
  return {
    suburb: item.suburb,
    state: item.state,
    postcode: item.postcode,
    label,
    value: label,
  };
});

export class LocalAULocationProvider implements LocationSearchProvider {
  search(query: string, limit = 8): LocationSuggestion[] {
    const trimmed = query.trim().toLowerCase();

    if (trimmed === "") {
      return LOCATIONS.slice(0, limit);
    }

    const isNumericQuery = /^\d{1,4}$/.test(trimmed);

    const postcodeExactMatches = isNumericQuery
      ? LOCATIONS.filter((item) => item.postcode === trimmed)
      : [];
    const postcodePrefixMatches = isNumericQuery
      ? LOCATIONS.filter(
          (item) =>
            item.postcode.startsWith(trimmed) &&
            !postcodeExactMatches.some((match) => match.label === item.label)
        )
      : [];

    const startsWithMatches = LOCATIONS.filter((item) => {
      if (
        postcodeExactMatches.some((match) => match.label === item.label) ||
        postcodePrefixMatches.some((match) => match.label === item.label)
      ) {
        return false;
      }

      return (
        item.suburb.toLowerCase().startsWith(trimmed) ||
        item.state.toLowerCase().startsWith(trimmed) ||
        (!isNumericQuery && item.postcode.startsWith(trimmed))
      );
    });

    const containsMatches = LOCATIONS.filter((item) => {
      if (
        postcodeExactMatches.some((match) => match.label === item.label) ||
        postcodePrefixMatches.some((match) => match.label === item.label) ||
        startsWithMatches.some((match) => match.label === item.label)
      ) {
        return false;
      }

      return (
        item.suburb.toLowerCase().includes(trimmed) ||
        item.postcode.includes(trimmed) ||
        item.state.toLowerCase().includes(trimmed)
      );
    });

    return [
      ...postcodeExactMatches,
      ...postcodePrefixMatches,
      ...startsWithMatches,
      ...containsMatches,
    ].slice(0, limit);
  }
}

export const localAULocationProvider = new LocalAULocationProvider();
