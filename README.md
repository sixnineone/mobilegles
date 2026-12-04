# mobilegles (compatibility)

Legacy OpenGL/GLES renderer module for MeUI. It is kept published so old imports
continue to build; it is **not** part of the current renderer stack and receives
no new features.

Use these modules instead:

| Old | Current |
|---|---|
| `mobilegles` renderer | [`meui-render-gl`](https://github.com/sixnineone/meui-render-gl) |
| `mobilegles` window/input | [`meui-sdl`](https://github.com/sixnineone/meui-sdl) |
| `meui-gl/render` device adapter | [`meui-render`](https://github.com/sixnineone/meui-render) |
| — | [`meui-render-sdlgpu`](https://github.com/sixnineone/meui-render-sdlgpu) for Vulkan/Metal/D3D12 |

The module is frozen at the last compatibility release; see `go.mod` for its
pinned `meui-sdl` version. New applications should not import it.

MIT.
