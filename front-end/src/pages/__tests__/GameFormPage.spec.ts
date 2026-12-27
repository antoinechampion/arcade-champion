import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import GameFormPage from '../GameFormPage.vue'
import * as client from '@/api/client'

const push = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push, replace: vi.fn() }),
  useRoute: () => ({ params: {} }),
  RouterLink: {
    template: '<a><slot /></a>',
  },
}))

describe('GameFormPage', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    push.mockClear()
  })

  it('shows a command input instead of platform search when Custom is selected', async () => {
    const wrapper = mount(GameFormPage, {
      global: {
        stubs: {
          PlatformGameSearch: true,
          ImageCropper: true,
        },
      },
    })

    const select = wrapper.find('select')
    expect(select.find('option[value="Custom"]').exists()).toBe(true)

    await select.setValue('Custom')
    await flushPromises()

    expect(wrapper.findComponent({ name: 'PlatformGameSearch' }).exists()).toBe(false)
    const commandInput = wrapper.find('fieldset input[type="text"]')
    expect(commandInput.exists()).toBe(true)
    expect(wrapper.find('fieldset').text()).toContain('Command')
  })

  it('saves a Custom game with the command as appId', async () => {
    const createSpy = vi.spyOn(client, 'createGame').mockResolvedValue({
      id: '1',
      title: 'My Script',
      platform: 'Custom',
      releaseYear: 2026,
      developer: 'Me',
      coverFilename: '',
      bannerFilename: '',
      appId: '/usr/bin/mygame --fullscreen',
    })

    const wrapper = mount(GameFormPage, {
      global: {
        stubs: {
          PlatformGameSearch: true,
          ImageCropper: true,
        },
      },
    })

    await wrapper.find('select').setValue('Custom')
    await wrapper.find('fieldset input[type="text"]').setValue('/usr/bin/mygame --fullscreen')

    const metadataInputs = wrapper.findAll('fieldset')[1].findAll('input')
    await metadataInputs[0].setValue('My Script')
    await metadataInputs[1].setValue('2026')
    await metadataInputs[2].setValue('Me')

    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(createSpy).toHaveBeenCalledWith(expect.objectContaining({
      platform: 'Custom',
      appId: '/usr/bin/mygame --fullscreen',
      title: 'My Script',
      releaseYear: 2026,
      developer: 'Me',
    }))
    expect(push).toHaveBeenCalledWith('/backoffice')
  })
})
