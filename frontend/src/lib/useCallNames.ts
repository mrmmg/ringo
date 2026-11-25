import { useContacts } from "@/stores/contacts";

/** Resolve a remote number to a display name through the contact lookup (T-055). */
export function useCallNames() {
  const contacts = useContacts();
  return {
    nameFor: (remote: string, fallback = "") => contacts.lookup(remote)?.name ?? (fallback || remote),
  };
}
