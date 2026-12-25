// VENDORED VERBATIM from LostCityRS/Client-TS (branch 289, commit 5368ee96217eedcd37f9ad645826ec24a007dc0d)
// source: src/io/OnDemandProvider.ts  blobSHA: 55915f18f94a0d5fbf5db8653542ffb4bacf926b
// Only this provenance header was added; file body is unmodified.
export default abstract class OnDemandProvider {
    abstract requestModel(id: number): void;
}
