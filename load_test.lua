-- load lua/plugins/load_test_langd.lua with require("plugins/load_test_langd")
-- in plugins.lua.

-- https://neovim.io/doc/user/lsp.html#vim.lsp.start()
-- local client = vim.lsp.start {
--     name = "langd",
--     cmd = {"/Users/fionn/code/langd/langd"}
--     -- root-dir
--     -- workspace_folders
-- }
--
-- if not client then
--     vim.notify("no client")
--     return
-- end
--
-- vim.api.nvim_create_autocmd("FileType", {
--     pattern = "markdown",
--     callback = function()
--         vim.notify("attaching")
--         vim.buf.lsp_attach_client(0, client)
--     end
-- })

vim.lsp.config["langd"] = {
    cmd = {"/Users/fionn/code/langd/langd"},
    filetypes = {"markdown"},
    root_markers = {".git"}
}

vim.lsp.enable("langd")
