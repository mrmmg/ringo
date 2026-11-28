import { describe, expect, it } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { ref } from "vue";
import ComboBox from "./ComboBox.vue";

const options = [
  { value: "", label: "System (Europe/Berlin)" },
  { value: "Asia/Tehran", label: "Asia/Tehran" },
  { value: "Europe/Paris", label: "Europe/Paris" },
  { value: "America/New_York", label: "America/New_York" },
];

function setup() {
  const value = ref("");
  const w = mount(ComboBox, {
    props: {
      label: "Time zone",
      options,
      placeholder: "Choose a time zone",
      searchPlaceholder: "Search a time zone",
      empty: "No match",
      modelValue: "",
      "onUpdate:modelValue": (v: string) => (value.value = v),
    },
  });
  return { w, value };
}

async function open(w: ReturnType<typeof setup>["w"]) {
  await w.find("button[aria-haspopup='listbox']").trigger("click");
  await flushPromises();
  return w.find("input[role='combobox']");
}

describe("ComboBox", () => {
  it("lists every option until the query narrows it", async () => {
    const { w } = setup();
    const input = await open(w);
    expect(w.findAll("[role=option]")).toHaveLength(4);

    await input.setValue("teh");
    expect(w.findAll("[role=option]").map((o) => o.text())).toEqual(["Asia/Tehran"]);
  });

  it("picks with Enter and reports the raw value", async () => {
    const { w, value } = setup();
    const input = await open(w);
    await input.setValue("paris");
    await input.trigger("keydown", { key: "Enter" });
    expect(value.value).toBe("Europe/Paris");
    expect(w.find("[role=listbox]").exists()).toBe(false);
  });

  it("moves with the arrow keys", async () => {
    const { w, value } = setup();
    const input = await open(w);
    await input.setValue("a"); // matches Tehran, Paris, New_York in list order
    await input.trigger("keydown", { key: "ArrowDown" }); // second match
    await input.trigger("keydown", { key: "Enter" });
    expect(value.value).toBe("Europe/Paris");
  });

  it("closes on Escape without changing the value", async () => {
    const { w, value } = setup();
    const input = await open(w);
    await input.setValue("paris");
    await input.trigger("keydown", { key: "Escape" });
    expect(value.value).toBe("");
    expect(w.find("[role=listbox]").exists()).toBe(false);
  });

  it("says so when nothing matches", async () => {
    const { w } = setup();
    const input = await open(w);
    await input.setValue("zzz");
    expect(w.findAll("[role=option]")).toHaveLength(0);
    expect(w.text()).toContain("No match");
  });

  it("shows the selected label in the closed control", async () => {
    const { w } = setup();
    await w.setProps({ modelValue: "Asia/Tehran" });
    expect(w.find("button[aria-haspopup='listbox']").text()).toContain("Asia/Tehran");
  });
});
