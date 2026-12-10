import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Model } from "@/gotypes";
import { useSelectedModel } from "./useSelectedModel";

const mocks = vi.hoisted(() => ({
  models: [] as Model[],
  modelsLoading: false,
  selectedModel: "",
  setSettings: vi.fn().mockResolvedValue(undefined),
  chatData: undefined as { chat?: { messages?: Array<{ model?: string }> } } | undefined,
  chatLoading: false,
}));

vi.mock("@tanstack/react-query", () => ({
  useQuery: () => ({ data: undefined }),
}));

vi.mock("./useModels", () => ({
  useModels: () => ({ data: mocks.models, isLoading: mocks.modelsLoading }),
}));

vi.mock("./useSettings.ts", () => ({
  useSettings: () => ({
    settings: {
      selectedModel: mocks.selectedModel,
      turboEnabled: false,
    },
    setSettings: mocks.setSettings,
  }),
}));

vi.mock("./useCloudStatus", () => ({
  useCloudStatus: () => ({ cloudDisabled: false }),
}));

vi.mock("./useChats", () => ({
  useChat: () => ({ data: mocks.chatData, isLoading: mocks.chatLoading }),
}));

let latest: ReturnType<typeof useSelectedModel>;
let tree: ReactTestRenderer;

function Probe({ chatId }: { chatId?: string }) {
  latest = useSelectedModel(chatId);
  return null;
}

beforeEach(() => {
  mocks.models = [];
  mocks.modelsLoading = false;
  mocks.selectedModel = "";
  mocks.setSettings.mockReset().mockResolvedValue(undefined);
  mocks.chatData = undefined;
  mocks.chatLoading = false;
  vi.stubGlobal("window", { OLLAMA_PLATFORM: "harmonyos" });
});

afterEach(async () => {
  if (tree) {
    await act(async () => tree.unmount());
  }
  vi.unstubAllGlobals();
});

describe("useSelectedModel on HarmonyOS", () => {
  it("drops a deleted model from dropdown and clears SelectedModel", async () => {
    mocks.selectedModel = "qwen3.5-9b-npu:latest";
    mocks.models = [new Model({ model: "gemma3:4b" })];

    await act(async () => {
      tree = create(<Probe />);
    });

    expect(latest.selectedModel).toBeNull();
    expect(latest.models.map((m) => m.model)).toEqual(["gemma3:4b"]);
    expect(mocks.setSettings).toHaveBeenCalledWith({ SelectedModel: "" });
  });

  it("switches to another local downloaded model if one remains", async () => {
    mocks.selectedModel = "qwen3.5-9b-npu:latest";
    mocks.models = [
      new Model({ model: "gemma3:4b" }),
      new Model({ model: "qwen3.5:9b", digest: "sha256:abc" }),
    ];

    await act(async () => {
      tree = create(<Probe />);
    });

    expect(latest.selectedModel).toBeNull();
    expect(mocks.setSettings).toHaveBeenCalledWith({
      SelectedModel: "qwen3.5:9b",
    });
  });

  it("does not restore a deleted model from chat history", async () => {
    mocks.selectedModel = "qwen3.5:9b";
    mocks.models = [new Model({ model: "qwen3.5:9b", digest: "sha256:abc" })];
    mocks.chatData = {
      chat: {
        messages: [{ model: "qwen3.5-9b-npu:latest" }],
      },
    };

    await act(async () => {
      tree = create(<Probe chatId="chat-1" />);
    });

    expect(mocks.setSettings).not.toHaveBeenCalled();
    expect(latest.selectedModel?.model).toBe("qwen3.5:9b");
  });
});
