import {
  clearExportedReportFiles,
  createExportFile,
} from "@/reports/export-files";

const mockFs = {
  exists: true,
  deleted: 0,
  created: [] as string[],
  failDelete: false,
};

jest.mock("expo-file-system", () => {
  class Directory {
    readonly uri: string;
    constructor(...parts: (string | { uri: string })[]) {
      this.uri = parts
        .map((part) => (typeof part === "string" ? part : part.uri))
        .join("/");
    }
    get exists() {
      return mockFs.exists;
    }
    delete() {
      if (mockFs.failDelete) throw new Error("io");
      mockFs.deleted += 1;
      mockFs.exists = false;
    }
    create() {
      mockFs.exists = true;
    }
  }
  class File {
    readonly uri: string;
    constructor(directory: { uri: string }, name: string) {
      this.uri = `${directory.uri}/${name}`;
    }
    create() {
      mockFs.created.push(this.uri);
    }
  }
  return { Directory, File, Paths: { cache: { uri: "cache" } } };
});

beforeEach(() => {
  mockFs.exists = true;
  mockFs.deleted = 0;
  mockFs.created = [];
  mockFs.failDelete = false;
});

describe("export files", () => {
  it("removes the whole exports folder when clearing", () => {
    clearExportedReportFiles();
    expect(mockFs.deleted).toBe(1);
    expect(mockFs.exists).toBe(false);
  });

  it("does nothing when there is no exports folder", () => {
    mockFs.exists = false;
    clearExportedReportFiles();
    expect(mockFs.deleted).toBe(0);
  });

  it("never throws, so logout and context switches are not blocked", () => {
    mockFs.failDelete = true;
    expect(() => clearExportedReportFiles()).not.toThrow();
  });

  it("drops earlier exports before creating a new file in the exports folder", () => {
    const file = createExportFile("penjualan-2026-12.csv");
    expect(mockFs.deleted).toBe(1);
    expect(file.uri).toBe("cache/exports/penjualan-2026-12.csv");
    expect(mockFs.created).toEqual(["cache/exports/penjualan-2026-12.csv"]);
  });
});
