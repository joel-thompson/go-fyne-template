# Widgets and layout

Build widgets separately from app and window startup. A test should be able to construct the same controls and exercise their behavior without starting the desktop event loop.

Choose the layout by asking **what should grow when the window grows?**

- To keep a short column of controls together at its natural size, stack them in a VBox and center the group.
- A results pane should expand while a toolbar stays at the top: put the toolbar on the top edge of a border layout and the results in its center. A VBox alone won't give the results the remaining height.
- Let the layout position and size its children. Changing the initial window size is not a fix for clipped labels or controls at smaller sizes.

Prefer standard widgets for labels, buttons, and inputs. After changing a layout, try a small window and a longer label before adding custom positioning.

Source: [Fyne standard layouts](https://docs.fyne.io/explore/layouts/).
