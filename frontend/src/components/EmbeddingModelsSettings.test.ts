import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import EmbeddingModelsSettings from './EmbeddingModelsSettings.vue';
import type { EmbeddingModelInfo } from '../types';

const backendMock = vi.hoisted(() => ({
  listEmbeddingModels: vi.fn(),
  saveEmbeddingModel: vi.fn(),
  downloadEmbeddingModel: vi.fn(),
}));

vi.mock('../api/backend', () => ({
  backend: backendMock,
}));

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn(() => () => {}),
  },
}));

const sampleModels: EmbeddingModelInfo[] = [
  {
    id: 'e5-base',
    displayName: 'E5 Base Multilingual',
    backend: 'fastembed',
    dimension: 768,
    isMultilingual: true,
    sourceType: 'huggingface',
    downloadStatus: 'ready',
  },
  {
    id: 'bge-small',
    displayName: 'BGE Small',
    backend: 'onnx',
    dimension: 384,
    isMultilingual: false,
    sourceType: 'huggingface',
    downloadStatus: 'pending',
  },
];

describe('EmbeddingModelsSettings.vue', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    backendMock.listEmbeddingModels.mockResolvedValue(sampleModels);
    backendMock.saveEmbeddingModel.mockResolvedValue({
      id: 'custom/model',
      displayName: 'Custom Model',
      backend: 'custom',
      dimension: 512,
      isMultilingual: false,
      sourceType: 'custom',
      downloadStatus: 'pending',
    });
    backendMock.downloadEmbeddingModel.mockResolvedValue({
      ...sampleModels[1],
      downloadStatus: 'ready',
    });
  });

  it('lists models and shows Download only for non-ready models', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    const items = wrapper.findAll('.model-item');
    expect(items).toHaveLength(2);
    expect(items[0].text()).toContain('E5 Base Multilingual');
    expect(items[0].text()).toContain('Ready');
    expect(items[0].find('button').exists()).toBe(false);

    expect(items[1].text()).toContain('BGE Small');
    expect(items[1].text()).not.toContain('Available');
    expect(items[1].find('button').text()).toBe('Download');
  });

  it('downloads a pending model and reloads catalog', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    await wrapper.find('.model-item button').trigger('click');
    await flushPromises();

    expect(backendMock.downloadEmbeddingModel).toHaveBeenCalledWith('bge-small');
    expect(backendMock.listEmbeddingModels).toHaveBeenCalledTimes(2);
  });

  it('opens custom model form and saves a new model', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    await wrapper.find('.card-header button').trigger('click');
    expect(wrapper.find('.custom-model-form').exists()).toBe(true);

    const inputs = wrapper.findAll('.custom-model-form input[type="text"]');
    await inputs[0].setValue('Custom Model');
    await inputs[1].setValue('custom/model');
    await wrapper.find('.custom-model-form input[type="number"]').setValue(512);

    await wrapper.find('.custom-model-form').trigger('submit');
    await flushPromises();

    expect(backendMock.saveEmbeddingModel).toHaveBeenCalledWith(
      expect.objectContaining({
        id: 'custom/model',
        displayName: 'Custom Model',
        dimension: 512,
        downloadStatus: 'pending',
      })
    );
    expect(wrapper.find('.custom-model-form').exists()).toBe(false);
    expect(backendMock.listEmbeddingModels).toHaveBeenCalledTimes(2);
  });
});
