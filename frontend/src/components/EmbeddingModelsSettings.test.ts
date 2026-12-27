import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import EmbeddingModelsSettings from './EmbeddingModelsSettings.vue';
import { __resetProjectsStoreForTests } from '../composables/useProjects';
import type { EmbeddingModelInfo } from '../types';

const backendMock = vi.hoisted(() => ({
  listEmbeddingModels: vi.fn(),
  saveEmbeddingModel: vi.fn(),
  downloadEmbeddingModel: vi.fn(),
  deleteEmbeddingModelDownload: vi.fn(),
  listProjects: vi.fn(),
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
    __resetProjectsStoreForTests();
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
    backendMock.deleteEmbeddingModelDownload.mockResolvedValue({
      ...sampleModels[0],
      downloadStatus: 'pending',
    });
    backendMock.listProjects.mockResolvedValue([]);
  });

  it('lists models and shows Delete only for ready models and Download for non-ready models', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    const items = wrapper.findAll('.model-item');
    expect(items).toHaveLength(2);
    expect(items[0].text()).toContain('E5 Base Multilingual');
    expect(items[0].text()).toContain('Ready');
    expect(items[0].find('button[aria-label="Delete downloaded files for E5 Base Multilingual"]').exists()).toBe(true);
    expect(items[0].find('button').text()).not.toContain('Download');

    expect(items[1].text()).toContain('BGE Small');
    expect(items[1].text()).not.toContain('Available');
    expect(items[1].find('button').text()).toBe('Download');
  });

  it('deletes a ready model download and reloads catalog', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    await wrapper
      .find('button[aria-label="Delete downloaded files for E5 Base Multilingual"]')
      .trigger('click');
    await flushPromises();

    expect(backendMock.deleteEmbeddingModelDownload).toHaveBeenCalledWith('e5-base');
    expect(backendMock.listEmbeddingModels).toHaveBeenCalledTimes(2);
  });

  it('blocks deletion and shows modal when a model is used by projects', async () => {
    backendMock.listProjects.mockResolvedValue([
      {
        id: 'proj-alpha',
        name: 'Alpha Project',
        config: { embeddingModel: 'e5-base' },
      },
      {
        id: 'proj-beta',
        name: 'Beta Project',
        config: { embeddingModel: 'other-model' },
      },
    ]);

    const wrapper = mount(EmbeddingModelsSettings, { attachTo: document.body });
    await flushPromises();

    await wrapper
      .find('button[aria-label="Delete downloaded files for E5 Base Multilingual"]')
      .trigger('click');
    await flushPromises();

    expect(backendMock.deleteEmbeddingModelDownload).not.toHaveBeenCalled();
    const bodyText = document.body.textContent || '';
    expect(bodyText).toContain('Cannot Delete Model');
    expect(bodyText).toContain('Alpha Project');
    expect(bodyText).not.toContain('Beta Project');
    wrapper.unmount();
  });

  it('downloads a pending model and reloads catalog', async () => {
    const wrapper = mount(EmbeddingModelsSettings);
    await flushPromises();

    const items = wrapper.findAll('.model-item');
    await items[1].find('button').trigger('click');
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
