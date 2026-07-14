export interface APIErrorItem {
  field?: string;
  code?: string;
  message: string;
}

export interface APIResponseEnvelope<TData> {
  success: boolean;
  message: string;
  data: TData;
  errors?: APIErrorItem[];
}
