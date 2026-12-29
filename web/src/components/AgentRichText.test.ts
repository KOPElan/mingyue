import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import AgentRichText from './AgentRichText.vue'

describe('AgentRichText Markdown & Mention rendering', () => {
  it('renders GFM markdown, code blocks with copy button, and @agent pills safely', async () => {
    setActivePinia(createPinia())
    const wrapper = mount(AgentRichText, {
      props: {
        text: [
          '## 修改总结',
          '',
          '请 @{agent:codex-arch} 检查以下内容：',
          '',
          '- 支持 **Markdown** 和 `inline_code`',
          '- [危险链接](javascript:alert(1)) 与 [安全链接](https://example.com)',
          '- 查看 [立项方案](./赵云救阿斗-立项方案.md)',
          '',
          '| Name | Count |',
          '| ---- | ----: |',
          '| Docs | 5 |',
          '',
          '<script>alert("xss")</script>',
          '',
          '```go',
          'fmt.Println("hi")',
          '```',
        ].join('\n'),
        workDir: '/home/elan/projects/adou',
        profiles: [
          {
            id: 1,
            slug: 'codex-arch',
            name: '架构评审',
            cli_type: 'codex',
            model: 'gpt-5.4',
            reasoning_effort: 'high',
            system_prompt: '',
            is_default: false,
            enabled: true,
            created_at: '',
            updated_at: '',
          },
        ],
      },
    })

    const html = wrapper.html()
    expect(wrapper.classes()).toContain('my-prose')
    const code = wrapper.get('.my-code-block.keep-light-text')
    expect(code.get('.my-code-block-pre code').text()).toBe('fmt.Println("hi")')
    expect(code.get('.agent-copy-code-btn').attributes('data-code')).toBe(encodeURIComponent('fmt.Println("hi")'))
    const table = wrapper.get('.my-table-wrap > table.my-table')
    expect(table.get('tbody td:last-child').text()).toBe('5')
    expect(table.get('thead th:last-child').attributes('style')).toContain('right')
    expect(html).toContain('<h2>修改总结</h2>')
    expect(html).toContain('架构评审')
    expect(html).toContain('<strong>Markdown</strong>')
    expect(html).toContain('agent-inline-code')
    expect(html).toContain('agent-copy-code-btn')
    expect(html).toContain('https://example.com')
    expect(html).not.toContain('href="javascript:')
    expect(html).not.toContain('<script>')
    expect(html).toContain('agent-file-link')
    expect(html).toContain(encodeURIComponent('/home/elan/projects/adou/赵云救阿斗-立项方案.md'))
    await wrapper.get('.agent-file-link').trigger('click')
    expect(wrapper.emitted('open-file')?.[0]?.[0]).toEqual({
      path: '/home/elan/projects/adou/赵云救阿斗-立项方案.md',
      label: '立项方案',
    })
    wrapper.unmount()
  })
})
