-- Options are automatically loaded before lazy.nvim startup
-- Default options that are always set: https://github.com/LazyVim/LazyVim/blob/main/lua/lazyvim/config/options.lua
-- Add any additional options here

local opt = vim.opt

opt.termguicolors = true
opt.relativenumber = true
opt.cursorline = true
opt.scrolloff = 8
opt.sidescrolloff = 8
opt.showmode = false
opt.pumheight = 10
opt.splitright = true
opt.splitbelow = true
opt.fillchars:append({ eob = " " })

if vim.g.neovide then
  vim.o.guifont = "JetBrainsMono Nerd Font:h12"
end
