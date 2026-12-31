import { expect, it, vi } from 'vitest'

import { saveFile } from '@/saveFile'

it('downloads the file under its name', () => {
  let name = ''
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
    name = this.download
  })
  saveFile(new Blob(['x']), 'backup.dump')
  expect(name).toBe('backup.dump')
})
