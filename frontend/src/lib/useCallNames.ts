import { useContacts } from "@/stores/contacts";

/**
 * Resolve a remote number to a display name (T-055). Order: local contact,
 * then the name the provider/PBX sent with the call, then the raw number —
 * that is how the provider's phonebook shows up without importing contacts.
 */
export function useCallNames() {
  const contacts = useContacts();
  return {
    nameFor: (remote: string, providerName = "", fallback = "") =>
      contacts.lookup(remote)?.name ?? (providerName || fallback || remote),
  };
}
