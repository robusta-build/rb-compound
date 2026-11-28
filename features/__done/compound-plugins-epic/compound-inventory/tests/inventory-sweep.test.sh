#!/usr/bin/env bash
# Acceptance sweep of compound-inventory: checks compound-inventory.inventory.md against git at its commit.
# Design: features/compound-plugins-epic/compound-inventory/compound-inventory.design.md §Boundaries
# Requirements: R-INVENTORY-61, R-INVENTORY-62
# Every pass reads the private repo at the commit of the inventory: the sweep is SKIP.

echo "SKIP inventory-sweep: reads the private repo the features left (compound-dogfood)"
exit 0
