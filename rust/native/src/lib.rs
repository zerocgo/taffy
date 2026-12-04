#[scarf::bridge]
#[allow(clippy::needless_pass_by_value)]
pub mod taffy {
    use std::collections::HashSet;
    use std::sync::{Mutex, PoisonError};

    use ::taffy::style_helpers;

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
    pub struct NodeId {
        pub raw: u64,
    }

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub struct Layout {
        pub order: u32,
        pub x: f32,
        pub y: f32,
        pub width: f32,
        pub height: f32,
        pub content_width: f32,
        pub content_height: f32,
    }

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub struct Size {
        pub width: f32,
        pub height: f32,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum Display {
        Block,
        #[default]
        Flex,
        Grid,
        None,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum BoxSizing {
        #[default]
        BorderBox,
        ContentBox,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum Overflow {
        #[default]
        Visible,
        Clip,
        Hidden,
        Scroll,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum FlexDirection {
        #[default]
        Row,
        Column,
        RowReverse,
        ColumnReverse,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum FlexWrap {
        #[default]
        NoWrap,
        Wrap,
        WrapReverse,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum Position {
        #[default]
        Relative,
        Absolute,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum AlignItems {
        #[default]
        Normal,
        Start,
        End,
        FlexStart,
        FlexEnd,
        Center,
        Baseline,
        Stretch,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum JustifyContent {
        #[default]
        Normal,
        Start,
        End,
        FlexStart,
        FlexEnd,
        Center,
        Stretch,
        SpaceBetween,
        SpaceEvenly,
        SpaceAround,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
    pub enum GridAutoFlow {
        #[default]
        Row,
        Column,
        RowDense,
        ColumnDense,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, Default, PartialEq)]
    pub enum Dimension {
        #[default]
        Auto,
        Length(f32),
        Percent(f32),
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub enum LengthPercentage {
        Length(f32),
        Percent(f32),
    }

    impl Default for LengthPercentage {
        fn default() -> Self {
            Self::Length(0.0)
        }
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub enum AvailableSpace {
        Definite(f32),
        MinContent,
        MaxContent,
    }

    #[scarf(export)]
    #[derive(Clone, Debug, PartialEq, Eq)]
    pub enum TaffyError {
        InvalidNode(u64),
        Layout(String),
    }

    #[scarf(record)]
    #[derive(Clone, Copy, Debug, Default, PartialEq)]
    pub struct Rect {
        pub left: LengthPercentage,
        pub right: LengthPercentage,
        pub top: LengthPercentage,
        pub bottom: LengthPercentage,
    }

    #[scarf(record)]
    #[derive(Clone, Copy, Debug, Default, PartialEq)]
    pub struct InsetRect {
        pub left: Dimension,
        pub right: Dimension,
        pub top: Dimension,
        pub bottom: Dimension,
    }

    #[scarf(record)]
    #[derive(Clone, Debug, PartialEq)]
    pub struct Style {
        pub display: Display,
        pub box_sizing: BoxSizing,
        pub overflow_x: Overflow,
        pub overflow_y: Overflow,
        pub scrollbar_width: f32,
        pub position: Position,
        pub inset: InsetRect,
        pub flex_direction: FlexDirection,
        pub flex_wrap: FlexWrap,
        pub align_items: AlignItems,
        pub align_self: AlignItems,
        pub align_content: JustifyContent,
        pub justify_content: JustifyContent,
        pub flex_grow: f32,
        pub flex_shrink: f32,
        pub flex_basis: Dimension,
        pub width: Dimension,
        pub height: Dimension,
        pub min_width: Dimension,
        pub min_height: Dimension,
        pub max_width: Dimension,
        pub max_height: Dimension,
        pub aspect_ratio: Option<f32>,
        pub gap_width: LengthPercentage,
        pub gap_height: LengthPercentage,
        pub padding: Rect,
        pub margin: Rect,
        pub border: Rect,
        pub grid_template_columns: Vec<f32>,
        pub grid_template_rows: Vec<f32>,
        pub grid_auto_flow: GridAutoFlow,
        pub grid_column_start: i16,
        pub grid_column_span: u16,
        pub grid_row_start: i16,
        pub grid_row_span: u16,
    }

    impl Default for Style {
        fn default() -> Self {
            Self {
                display: Display::Flex,
                box_sizing: BoxSizing::BorderBox,
                overflow_x: Overflow::Visible,
                overflow_y: Overflow::Visible,
                scrollbar_width: 0.0,
                position: Position::Relative,
                inset: InsetRect::default(),
                flex_direction: FlexDirection::Row,
                flex_wrap: FlexWrap::NoWrap,
                align_items: AlignItems::Normal,
                align_self: AlignItems::Normal,
                align_content: JustifyContent::Normal,
                justify_content: JustifyContent::Normal,
                flex_grow: 0.0,
                flex_shrink: 1.0,
                flex_basis: Dimension::Auto,
                width: Dimension::Auto,
                height: Dimension::Auto,
                min_width: Dimension::Auto,
                min_height: Dimension::Auto,
                max_width: Dimension::Auto,
                max_height: Dimension::Auto,
                aspect_ratio: None,
                gap_width: LengthPercentage::Length(0.0),
                gap_height: LengthPercentage::Length(0.0),
                padding: Rect::default(),
                margin: Rect::default(),
                border: Rect::default(),
                grid_template_columns: Vec::new(),
                grid_template_rows: Vec::new(),
                grid_auto_flow: GridAutoFlow::Row,
                grid_column_start: 0,
                grid_column_span: 0,
                grid_row_start: 0,
                grid_row_span: 0,
            }
        }
    }

    #[scarf(record)]
    #[derive(Clone, Debug, PartialEq)]
    pub struct NodeStyleUpdate {
        pub node: NodeId,
        pub style: Style,
    }

    #[scarf(callback)]
    pub trait MeasureFunc: Send + Sync {
        fn measure(
            &self,
            node_id: u64,
            known_width: Option<f32>,
            known_height: Option<f32>,
            available_width: AvailableSpace,
            available_height: AvailableSpace,
        ) -> Size;
    }

    struct TreeState {
        tree: ::taffy::TaffyTree<u64>,
        nodes: HashSet<u64>,
    }

    impl TreeState {
        fn new() -> Self {
            Self {
                tree: ::taffy::TaffyTree::new(),
                nodes: HashSet::new(),
            }
        }

        fn ensure_node(&self, id: NodeId) -> Result<::taffy::NodeId, TaffyError> {
            if self.nodes.contains(&id.raw) {
                Ok(::taffy::NodeId::from(id.raw))
            } else {
                Err(TaffyError::InvalidNode(id.raw))
            }
        }
    }

    #[scarf(object)]
    pub struct Tree {
        inner: Mutex<TreeState>,
    }

    fn convert_display(d: Display) -> ::taffy::Display {
        match d {
            Display::Block => ::taffy::Display::Block,
            Display::Flex => ::taffy::Display::Flex,
            Display::Grid => ::taffy::Display::Grid,
            Display::None => ::taffy::Display::None,
        }
    }

    fn convert_box_sizing(b: BoxSizing) -> ::taffy::BoxSizing {
        match b {
            BoxSizing::BorderBox => ::taffy::BoxSizing::BorderBox,
            BoxSizing::ContentBox => ::taffy::BoxSizing::ContentBox,
        }
    }

    fn convert_overflow(o: Overflow) -> ::taffy::Overflow {
        match o {
            Overflow::Visible => ::taffy::Overflow::Visible,
            Overflow::Clip => ::taffy::Overflow::Clip,
            Overflow::Hidden => ::taffy::Overflow::Hidden,
            Overflow::Scroll => ::taffy::Overflow::Scroll,
        }
    }

    fn convert_position(p: Position) -> ::taffy::Position {
        match p {
            Position::Relative => ::taffy::Position::Relative,
            Position::Absolute => ::taffy::Position::Absolute,
        }
    }

    fn convert_flex_direction(d: FlexDirection) -> ::taffy::FlexDirection {
        match d {
            FlexDirection::Row => ::taffy::FlexDirection::Row,
            FlexDirection::Column => ::taffy::FlexDirection::Column,
            FlexDirection::RowReverse => ::taffy::FlexDirection::RowReverse,
            FlexDirection::ColumnReverse => ::taffy::FlexDirection::ColumnReverse,
        }
    }

    fn convert_flex_wrap(w: FlexWrap) -> ::taffy::FlexWrap {
        match w {
            FlexWrap::NoWrap => ::taffy::FlexWrap::NoWrap,
            FlexWrap::Wrap => ::taffy::FlexWrap::Wrap,
            FlexWrap::WrapReverse => ::taffy::FlexWrap::WrapReverse,
        }
    }

    fn convert_align_items(a: AlignItems) -> ::taffy::AlignItems {
        match a {
            AlignItems::Normal => ::taffy::AlignItems::NORMAL,
            AlignItems::Start => ::taffy::AlignItems::START,
            AlignItems::End => ::taffy::AlignItems::END,
            AlignItems::FlexStart => ::taffy::AlignItems::FLEX_START,
            AlignItems::FlexEnd => ::taffy::AlignItems::FLEX_END,
            AlignItems::Center => ::taffy::AlignItems::CENTER,
            AlignItems::Baseline => ::taffy::AlignItems::BASELINE,
            AlignItems::Stretch => ::taffy::AlignItems::STRETCH,
        }
    }

    fn convert_align_self(a: AlignItems) -> Option<::taffy::AlignSelf> {
        match a {
            AlignItems::Normal => None,
            other => Some(convert_align_items(other)),
        }
    }

    fn convert_justify_content(j: JustifyContent) -> ::taffy::JustifyContent {
        match j {
            JustifyContent::Normal => ::taffy::JustifyContent::NORMAL,
            JustifyContent::Start => ::taffy::JustifyContent::START,
            JustifyContent::End => ::taffy::JustifyContent::END,
            JustifyContent::FlexStart => ::taffy::JustifyContent::FLEX_START,
            JustifyContent::FlexEnd => ::taffy::JustifyContent::FLEX_END,
            JustifyContent::Center => ::taffy::JustifyContent::CENTER,
            JustifyContent::Stretch => ::taffy::JustifyContent::STRETCH,
            JustifyContent::SpaceBetween => ::taffy::JustifyContent::SPACE_BETWEEN,
            JustifyContent::SpaceEvenly => ::taffy::JustifyContent::SPACE_EVENLY,
            JustifyContent::SpaceAround => ::taffy::JustifyContent::SPACE_AROUND,
        }
    }

    fn convert_grid_auto_flow(f: GridAutoFlow) -> ::taffy::GridAutoFlow {
        match f {
            GridAutoFlow::Row => ::taffy::GridAutoFlow::Row,
            GridAutoFlow::Column => ::taffy::GridAutoFlow::Column,
            GridAutoFlow::RowDense => ::taffy::GridAutoFlow::RowDense,
            GridAutoFlow::ColumnDense => ::taffy::GridAutoFlow::ColumnDense,
        }
    }

    fn convert_dimension(d: Dimension) -> ::taffy::Dimension {
        match d {
            Dimension::Auto => ::taffy::Dimension::auto(),
            Dimension::Length(v) => ::taffy::Dimension::length(v),
            Dimension::Percent(v) => ::taffy::Dimension::percent(v),
        }
    }

    fn convert_dimension_to_lpa(d: Dimension) -> ::taffy::LengthPercentageAuto {
        match d {
            Dimension::Auto => ::taffy::LengthPercentageAuto::auto(),
            Dimension::Length(v) => ::taffy::LengthPercentageAuto::length(v),
            Dimension::Percent(v) => ::taffy::LengthPercentageAuto::percent(v),
        }
    }

    fn convert_lp(lp: LengthPercentage) -> ::taffy::LengthPercentage {
        match lp {
            LengthPercentage::Length(v) => ::taffy::LengthPercentage::length(v),
            LengthPercentage::Percent(v) => ::taffy::LengthPercentage::percent(v),
        }
    }

    fn convert_lp_to_lpa(lp: LengthPercentage) -> ::taffy::LengthPercentageAuto {
        match lp {
            LengthPercentage::Length(v) => ::taffy::LengthPercentageAuto::length(v),
            LengthPercentage::Percent(v) => ::taffy::LengthPercentageAuto::percent(v),
        }
    }

    fn convert_rect_lp(r: Rect) -> ::taffy::Rect<::taffy::LengthPercentage> {
        ::taffy::Rect {
            left: convert_lp(r.left),
            right: convert_lp(r.right),
            top: convert_lp(r.top),
            bottom: convert_lp(r.bottom),
        }
    }

    fn convert_rect_lpa(r: Rect) -> ::taffy::Rect<::taffy::LengthPercentageAuto> {
        ::taffy::Rect {
            left: convert_lp_to_lpa(r.left),
            right: convert_lp_to_lpa(r.right),
            top: convert_lp_to_lpa(r.top),
            bottom: convert_lp_to_lpa(r.bottom),
        }
    }

    fn convert_inset_rect(r: InsetRect) -> ::taffy::Rect<::taffy::LengthPercentageAuto> {
        ::taffy::Rect {
            left: convert_dimension_to_lpa(r.left),
            right: convert_dimension_to_lpa(r.right),
            top: convert_dimension_to_lpa(r.top),
            bottom: convert_dimension_to_lpa(r.bottom),
        }
    }

    fn convert_available_space(space: AvailableSpace) -> ::taffy::AvailableSpace {
        match space {
            AvailableSpace::Definite(v) => ::taffy::AvailableSpace::Definite(v),
            AvailableSpace::MinContent => ::taffy::AvailableSpace::MinContent,
            AvailableSpace::MaxContent => ::taffy::AvailableSpace::MaxContent,
        }
    }

    fn from_taffy_available_space(space: ::taffy::AvailableSpace) -> AvailableSpace {
        match space {
            ::taffy::AvailableSpace::Definite(v) => AvailableSpace::Definite(v),
            ::taffy::AvailableSpace::MinContent => AvailableSpace::MinContent,
            ::taffy::AvailableSpace::MaxContent => AvailableSpace::MaxContent,
        }
    }

    fn convert_grid_tracks(tracks: Vec<f32>) -> Vec<::taffy::GridTemplateComponent<String>> {
        tracks
            .into_iter()
            .map(|track| {
                if track > 0.0 && track.is_finite() {
                    style_helpers::fr(track)
                } else {
                    style_helpers::auto()
                }
            })
            .collect()
    }

    fn convert_grid_placement(start: i16, span: u16) -> ::taffy::Line<::taffy::GridPlacement> {
        let start_placement = if start != 0 {
            style_helpers::line(start)
        } else {
            ::taffy::GridPlacement::Auto
        };
        let end_placement = if span > 0 {
            style_helpers::span(span)
        } else {
            ::taffy::GridPlacement::Auto
        };
        ::taffy::Line {
            start: start_placement,
            end: end_placement,
        }
    }

    fn convert_style(style: Style) -> ::taffy::Style {
        let grid_template_columns = convert_grid_tracks(style.grid_template_columns);
        let grid_template_rows = convert_grid_tracks(style.grid_template_rows);
        let aspect_ratio = style.aspect_ratio.filter(|v| *v > 0.0 && v.is_finite());

        ::taffy::Style {
            display: convert_display(style.display),
            box_sizing: convert_box_sizing(style.box_sizing),
            overflow: ::taffy::Point {
                x: convert_overflow(style.overflow_x),
                y: convert_overflow(style.overflow_y),
            },
            scrollbar_width: style.scrollbar_width,
            position: convert_position(style.position),
            inset: convert_inset_rect(style.inset),
            flex_direction: convert_flex_direction(style.flex_direction),
            flex_wrap: convert_flex_wrap(style.flex_wrap),
            align_items: convert_align_items(style.align_items),
            align_self: convert_align_self(style.align_self),
            align_content: convert_justify_content(style.align_content),
            justify_content: convert_justify_content(style.justify_content),
            flex_grow: style.flex_grow,
            flex_shrink: style.flex_shrink,
            flex_basis: convert_dimension(style.flex_basis),
            size: ::taffy::Size {
                width: convert_dimension(style.width),
                height: convert_dimension(style.height),
            },
            min_size: ::taffy::Size {
                width: convert_dimension_to_lpa(style.min_width),
                height: convert_dimension_to_lpa(style.min_height),
            },
            max_size: ::taffy::Size {
                width: convert_dimension_to_lpa(style.max_width),
                height: convert_dimension_to_lpa(style.max_height),
            },
            aspect_ratio,
            gap: ::taffy::Size {
                width: convert_lp(style.gap_width),
                height: convert_lp(style.gap_height),
            },
            padding: convert_rect_lp(style.padding),
            margin: convert_rect_lpa(style.margin),
            border: convert_rect_lp(style.border),
            grid_template_columns,
            grid_template_rows,
            grid_auto_flow: convert_grid_auto_flow(style.grid_auto_flow),
            grid_column: convert_grid_placement(style.grid_column_start, style.grid_column_span),
            grid_row: convert_grid_placement(style.grid_row_start, style.grid_row_span),
            ..::taffy::Style::DEFAULT
        }
    }

    fn convert_layout(layout: &::taffy::Layout) -> Layout {
        Layout {
            order: layout.order,
            x: layout.location.x,
            y: layout.location.y,
            width: layout.size.width,
            height: layout.size.height,
            content_width: layout.content_box_width(),
            content_height: layout.content_box_height(),
        }
    }

    fn map_taffy_error(err: ::taffy::TaffyError) -> TaffyError {
        match err {
            ::taffy::TaffyError::InvalidParentNode(id)
            | ::taffy::TaffyError::InvalidChildNode(id)
            | ::taffy::TaffyError::InvalidInputNode(id) => TaffyError::InvalidNode(u64::from(id)),
            other => TaffyError::Layout(other.to_string()),
        }
    }

    impl Tree {
        #[scarf(export)]
        pub fn new() -> Self {
            Self {
                inner: Mutex::new(TreeState::new()),
            }
        }

        #[scarf(export)]
        pub fn new_leaf(&self, style: Style) -> Result<NodeId, TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let id = state
                .tree
                .new_leaf(convert_style(style))
                .map_err(map_taffy_error)?;
            let raw = u64::from(id);
            state.nodes.insert(raw);
            Ok(NodeId { raw })
        }

        #[scarf(export)]
        pub fn new_leaf_with_context(&self, style: Style, tag: u64) -> Result<NodeId, TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let id = state
                .tree
                .new_leaf_with_context(convert_style(style), tag)
                .map_err(map_taffy_error)?;
            let raw = u64::from(id);
            state.nodes.insert(raw);
            Ok(NodeId { raw })
        }

        #[scarf(export)]
        pub fn new_leaves(&self, styles: Vec<Style>) -> Result<Vec<NodeId>, TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let mut out = Vec::with_capacity(styles.len());
            for style in styles {
                let id = state
                    .tree
                    .new_leaf(convert_style(style))
                    .map_err(map_taffy_error)?;
                let raw = u64::from(id);
                state.nodes.insert(raw);
                out.push(NodeId { raw });
            }
            Ok(out)
        }

        #[scarf(export)]
        pub fn new_with_children(
            &self,
            style: Style,
            children: &[NodeId],
        ) -> Result<NodeId, TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let mut seen = HashSet::with_capacity(children.len());
            let mut raw_children = Vec::with_capacity(children.len());
            for &child in children {
                let raw_child = state.ensure_node(child)?;
                if !seen.insert(child.raw) {
                    return Err(TaffyError::Layout(format!(
                        "duplicate child node {}",
                        child.raw
                    )));
                }
                raw_children.push(raw_child);
            }
            let id = state
                .tree
                .new_with_children(convert_style(style), &raw_children)
                .map_err(map_taffy_error)?;
            let raw = u64::from(id);
            state.nodes.insert(raw);
            Ok(NodeId { raw })
        }

        #[scarf(export)]
        pub fn add_child(&self, parent: NodeId, child: NodeId) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let parent_id = state.ensure_node(parent)?;
            let child_id = state.ensure_node(child)?;
            if parent.raw == child.raw {
                return Err(TaffyError::Layout(format!(
                    "cannot add node {} as a child of itself",
                    parent.raw
                )));
            }
            state
                .tree
                .add_child(parent_id, child_id)
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn set_children(&self, parent: NodeId, children: &[NodeId]) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let parent_id = state.ensure_node(parent)?;
            let mut seen = HashSet::with_capacity(children.len());
            let mut raw_children = Vec::with_capacity(children.len());
            for &child in children {
                let raw_child = state.ensure_node(child)?;
                if child.raw == parent.raw {
                    return Err(TaffyError::Layout(format!(
                        "cannot add node {} as a child of itself",
                        parent.raw
                    )));
                }
                if !seen.insert(child.raw) {
                    return Err(TaffyError::Layout(format!(
                        "duplicate child node {}",
                        child.raw
                    )));
                }
                raw_children.push(raw_child);
            }
            state
                .tree
                .set_children(parent_id, &raw_children)
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn set_style(&self, node: NodeId, style: Style) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let node_id = state.ensure_node(node)?;
            state
                .tree
                .set_style(node_id, convert_style(style))
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn set_styles(&self, updates: Vec<NodeStyleUpdate>) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            for update in &updates {
                state.ensure_node(update.node)?;
            }
            for update in updates {
                let node_id = ::taffy::NodeId::from(update.node.raw);
                state
                    .tree
                    .set_style(node_id, convert_style(update.style))
                    .map_err(map_taffy_error)?;
            }
            Ok(())
        }

        #[scarf(export)]
        pub fn set_node_context(&self, node: NodeId, tag: Option<u64>) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let node_id = state.ensure_node(node)?;
            state
                .tree
                .set_node_context(node_id, tag)
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn remove(&self, node: NodeId) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let node_id = state.ensure_node(node)?;
            state.tree.remove(node_id).map_err(map_taffy_error)?;
            state.nodes.remove(&node.raw);
            Ok(())
        }

        #[scarf(export)]
        pub fn clear(&self) {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            state.tree.clear();
            state.nodes.clear();
        }

        #[scarf(export)]
        pub fn compute_layout(
            &self,
            root: NodeId,
            available_width: AvailableSpace,
            available_height: AvailableSpace,
        ) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let root_id = state.ensure_node(root)?;
            let available = ::taffy::Size {
                width: convert_available_space(available_width),
                height: convert_available_space(available_height),
            };
            state
                .tree
                .compute_layout(root_id, available)
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn compute_layout_with_measure(
            &self,
            root: NodeId,
            available_width: AvailableSpace,
            available_height: AvailableSpace,
            measure: &dyn MeasureFunc,
        ) -> Result<(), TaffyError> {
            let mut state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let root_id = state.ensure_node(root)?;
            let available = ::taffy::Size {
                width: convert_available_space(available_width),
                height: convert_available_space(available_height),
            };
            state
                .tree
                .compute_layout_with_measure(
                    root_id,
                    available,
                    |inputs, _node_id, node_context, style| {
                        ::taffy::compute_leaf_layout(
                            inputs,
                            style,
                            |_, _| 0.0,
                            |known_dimensions, available_space| {
                                if let ::taffy::Size {
                                    width: Some(width),
                                    height: Some(height),
                                } = known_dimensions
                                {
                                    return ::taffy::Size { width, height };
                                }
                                let Some(&mut tag) = node_context else {
                                    return ::taffy::Size::ZERO;
                                };
                                let measured = measure.measure(
                                    tag,
                                    known_dimensions.width,
                                    known_dimensions.height,
                                    from_taffy_available_space(available_space.width),
                                    from_taffy_available_space(available_space.height),
                                );
                                ::taffy::Size {
                                    width: measured.width,
                                    height: measured.height,
                                }
                            },
                        )
                    },
                )
                .map_err(map_taffy_error)
        }

        #[scarf(export)]
        pub fn layout(&self, node: NodeId) -> Result<Layout, TaffyError> {
            let state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let node_id = state.ensure_node(node)?;
            let layout = state.tree.layout(node_id).map_err(map_taffy_error)?;
            Ok(convert_layout(layout))
        }

        #[scarf(export)]
        pub fn layouts_into(
            &self,
            nodes: &[NodeId],
            out: &mut [Layout],
        ) -> Result<usize, TaffyError> {
            let state = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let count = nodes.len().min(out.len());
            for &node in &nodes[..count] {
                state.ensure_node(node)?;
            }
            for (dst, &node) in out[..count].iter_mut().zip(&nodes[..count]) {
                let raw = ::taffy::NodeId::from(node.raw);
                let layout = state.tree.layout(raw).map_err(map_taffy_error)?;
                *dst = convert_layout(layout);
            }
            Ok(count)
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::{AtomicUsize, Ordering};

    use super::taffy::{
        AlignItems, AvailableSpace, BoxSizing, Dimension, Display, FlexDirection, GridAutoFlow,
        InsetRect, JustifyContent, Layout, LengthPercentage, MeasureFunc, NodeId, NodeStyleUpdate,
        Overflow, Position, Rect, Size, Style, TaffyError, Tree,
    };

    fn uniform_rect(v: f32) -> Rect {
        let lp = LengthPercentage::Length(v);
        Rect {
            left: lp,
            right: lp,
            top: lp,
            bottom: lp,
        }
    }

    #[test]
    fn flexbox_row_centering_and_padding() {
        let tree = Tree::new();
        let child = tree
            .new_leaf(Style {
                width: Dimension::Length(60.0),
                height: Dimension::Length(40.0),
                ..Style::default()
            })
            .unwrap();
        let root = tree
            .new_with_children(
                Style {
                    display: Display::Flex,
                    flex_direction: FlexDirection::Row,
                    align_items: AlignItems::Center,
                    justify_content: JustifyContent::Center,
                    width: Dimension::Length(200.0),
                    height: Dimension::Length(100.0),
                    padding: uniform_rect(10.0),
                    ..Style::default()
                },
                &[child],
            )
            .unwrap();

        tree.compute_layout(
            root,
            AvailableSpace::Definite(200.0),
            AvailableSpace::Definite(100.0),
        )
        .unwrap();

        let root_layout = tree.layout(root).unwrap();
        assert_eq!(root_layout.width, 200.0);
        assert_eq!(root_layout.height, 100.0);
        assert_eq!(root_layout.content_width, 180.0);
        assert_eq!(root_layout.content_height, 80.0);

        let child_layout = tree.layout(child).unwrap();
        assert_eq!(child_layout.x, 70.0);
        assert_eq!(child_layout.y, 30.0);
        assert_eq!(child_layout.width, 60.0);
        assert_eq!(child_layout.height, 40.0);
    }

    #[test]
    fn flex_grow_distribution_with_gap() {
        let tree = Tree::new();
        let a = tree
            .new_leaf(Style {
                flex_grow: 1.0,
                height: Dimension::Length(50.0),
                ..Style::default()
            })
            .unwrap();
        let b = tree
            .new_leaf(Style {
                flex_grow: 2.0,
                height: Dimension::Length(50.0),
                ..Style::default()
            })
            .unwrap();
        let root = tree
            .new_with_children(
                Style {
                    width: Dimension::Length(310.0),
                    height: Dimension::Length(50.0),
                    gap_width: LengthPercentage::Length(10.0),
                    ..Style::default()
                },
                &[a, b],
            )
            .unwrap();

        tree.compute_layout(
            root,
            AvailableSpace::Definite(310.0),
            AvailableSpace::Definite(50.0),
        )
        .unwrap();

        let mut batch = [Layout {
            order: 0,
            x: 0.0,
            y: 0.0,
            width: 0.0,
            height: 0.0,
            content_width: 0.0,
            content_height: 0.0,
        }; 2];
        let written = tree.layouts_into(&[a, b], &mut batch).unwrap();
        assert_eq!(written, 2);
        assert_eq!((batch[0].x, batch[0].width), (0.0, 100.0));
        assert_eq!((batch[1].x, batch[1].width), (110.0, 200.0));
    }

    #[test]
    fn css_grid_fractional_columns_rows_and_span() {
        let tree = Tree::new();
        let header = tree
            .new_leaf(Style {
                grid_column_start: 1,
                grid_column_span: 2,
                grid_row_start: 1,
                grid_row_span: 1,
                ..Style::default()
            })
            .unwrap();
        let left = tree.new_leaf(Style::default()).unwrap();
        let right = tree.new_leaf(Style::default()).unwrap();
        let grid = tree
            .new_with_children(
                Style {
                    display: Display::Grid,
                    width: Dimension::Length(310.0),
                    height: Dimension::Length(160.0),
                    gap_width: LengthPercentage::Length(10.0),
                    gap_height: LengthPercentage::Length(10.0),
                    grid_template_columns: vec![1.0, 2.0],
                    grid_template_rows: vec![1.0, 2.0],
                    grid_auto_flow: GridAutoFlow::Row,
                    ..Style::default()
                },
                &[header, left, right],
            )
            .unwrap();

        tree.compute_layout(
            grid,
            AvailableSpace::Definite(310.0),
            AvailableSpace::Definite(160.0),
        )
        .unwrap();

        let h = tree.layout(header).unwrap();
        let l = tree.layout(left).unwrap();
        let r = tree.layout(right).unwrap();
        assert_eq!((h.x, h.y, h.width, h.height), (0.0, 0.0, 310.0, 50.0));
        assert_eq!((l.x, l.y, l.width, l.height), (0.0, 60.0, 100.0, 100.0));
        assert_eq!((r.x, r.y, r.width, r.height), (110.0, 60.0, 200.0, 100.0));
    }

    #[test]
    fn absolute_inset_box_sizing_aspect_ratio_and_overflow() {
        let tree = Tree::new();
        let badge = tree
            .new_leaf(Style {
                position: Position::Absolute,
                inset: InsetRect {
                    left: Dimension::Length(12.0),
                    top: Dimension::Length(8.0),
                    right: Dimension::Auto,
                    bottom: Dimension::Auto,
                },
                width: Dimension::Length(40.0),
                aspect_ratio: Some(2.0),
                ..Style::default()
            })
            .unwrap();
        let content_box = tree
            .new_leaf(Style {
                box_sizing: BoxSizing::ContentBox,
                width: Dimension::Length(50.0),
                height: Dimension::Length(30.0),
                padding: uniform_rect(5.0),
                align_self: AlignItems::FlexEnd,
                overflow_x: Overflow::Scroll,
                overflow_y: Overflow::Hidden,
                scrollbar_width: 12.0,
                ..Style::default()
            })
            .unwrap();
        let root = tree
            .new_with_children(
                Style {
                    width: Dimension::Length(200.0),
                    height: Dimension::Length(100.0),
                    align_items: AlignItems::FlexStart,
                    ..Style::default()
                },
                &[badge, content_box],
            )
            .unwrap();

        tree.compute_layout(
            root,
            AvailableSpace::Definite(200.0),
            AvailableSpace::Definite(100.0),
        )
        .unwrap();

        let bl = tree.layout(badge).unwrap();
        assert_eq!((bl.x, bl.y, bl.width, bl.height), (12.0, 8.0, 40.0, 20.0));

        let cb = tree.layout(content_box).unwrap();
        assert_eq!((cb.width, cb.height, cb.y), (60.0, 40.0, 60.0));
    }

    #[test]
    fn compute_layout_with_measure_callback() {
        struct WrappingText {
            calls: AtomicUsize,
        }

        impl MeasureFunc for WrappingText {
            fn measure(
                &self,
                node_id: u64,
                known_width: Option<f32>,
                known_height: Option<f32>,
                available_width: AvailableSpace,
                _available_height: AvailableSpace,
            ) -> Size {
                self.calls.fetch_add(1, Ordering::Relaxed);
                assert_eq!(node_id, 42);
                let text_len = 20.0_f32;
                let char_w = 10.0_f32;
                let line_h = 20.0_f32;
                let max_w = match known_width {
                    Some(w) => w,
                    None => match available_width {
                        AvailableSpace::Definite(w) => w,
                        AvailableSpace::MinContent => char_w,
                        AvailableSpace::MaxContent => text_len * char_w,
                    },
                };
                let chars_per_line = (max_w / char_w).floor().max(1.0);
                let lines = (text_len / chars_per_line).ceil();
                Size {
                    width: known_width.unwrap_or((text_len * char_w).min(max_w)),
                    height: known_height.unwrap_or(lines * line_h),
                }
            }
        }

        let tree = Tree::new();
        let unmeasured = tree
            .new_leaf(Style {
                width: Dimension::Length(50.0),
                height: Dimension::Length(10.0),
                ..Style::default()
            })
            .unwrap();
        let text = tree.new_leaf_with_context(Style::default(), 42).unwrap();
        let root = tree
            .new_with_children(
                Style {
                    flex_direction: FlexDirection::Column,
                    width: Dimension::Length(100.0),
                    ..Style::default()
                },
                &[unmeasured, text],
            )
            .unwrap();

        let measurer = WrappingText {
            calls: AtomicUsize::new(0),
        };
        tree.compute_layout_with_measure(
            root,
            AvailableSpace::Definite(100.0),
            AvailableSpace::MaxContent,
            &measurer,
        )
        .unwrap();

        assert!(measurer.calls.load(Ordering::Relaxed) >= 1);
        let tl = tree.layout(text).unwrap();
        assert_eq!((tl.y, tl.width, tl.height), (10.0, 100.0, 40.0));
    }

    #[test]
    fn batch_new_leaves_and_set_styles() {
        let tree = Tree::new();
        let leaves = tree
            .new_leaves(vec![
                Style {
                    width: Dimension::Length(10.0),
                    height: Dimension::Length(10.0),
                    ..Style::default()
                },
                Style {
                    width: Dimension::Length(20.0),
                    height: Dimension::Length(10.0),
                    ..Style::default()
                },
            ])
            .unwrap();
        assert_eq!(leaves.len(), 2);

        let root = tree.new_with_children(Style::default(), &leaves).unwrap();
        tree.set_styles(vec![
            NodeStyleUpdate {
                node: leaves[0],
                style: Style {
                    width: Dimension::Length(40.0),
                    height: Dimension::Length(15.0),
                    ..Style::default()
                },
            },
            NodeStyleUpdate {
                node: leaves[1],
                style: Style {
                    width: Dimension::Length(60.0),
                    height: Dimension::Length(25.0),
                    ..Style::default()
                },
            },
        ])
        .unwrap();

        tree.compute_layout(root, AvailableSpace::MaxContent, AvailableSpace::MaxContent)
            .unwrap();
        let l0 = tree.layout(leaves[0]).unwrap();
        let l1 = tree.layout(leaves[1]).unwrap();
        assert_eq!((l0.x, l0.width, l0.height), (0.0, 40.0, 15.0));
        assert_eq!((l1.x, l1.width, l1.height), (40.0, 60.0, 25.0));

        let bogus = NodeId { raw: 777_777 };
        assert_eq!(
            tree.set_styles(vec![
                NodeStyleUpdate {
                    node: leaves[0],
                    style: Style::default(),
                },
                NodeStyleUpdate {
                    node: bogus,
                    style: Style::default(),
                },
            ]),
            Err(TaffyError::InvalidNode(777_777))
        );
    }

    #[test]
    fn invalid_and_removed_nodes_return_typed_error() {
        let tree = Tree::new();
        let bogus = NodeId { raw: 999_999 };
        assert_eq!(tree.layout(bogus), Err(TaffyError::InvalidNode(999_999)));

        let node = tree.new_leaf(Style::default()).unwrap();
        tree.remove(node).unwrap();
        assert_eq!(tree.layout(node), Err(TaffyError::InvalidNode(node.raw)));

        let n2 = tree.new_leaf(Style::default()).unwrap();
        tree.clear();
        assert_eq!(
            tree.set_style(n2, Style::default()),
            Err(TaffyError::InvalidNode(n2.raw))
        );
    }

    #[test]
    fn set_style_and_set_children_recompute() {
        let tree = Tree::new();
        let a = tree
            .new_leaf(Style {
                width: Dimension::Length(20.0),
                height: Dimension::Length(20.0),
                ..Style::default()
            })
            .unwrap();
        let b = tree
            .new_leaf(Style {
                width: Dimension::Length(30.0),
                height: Dimension::Length(20.0),
                ..Style::default()
            })
            .unwrap();
        let root = tree.new_leaf(Style::default()).unwrap();
        tree.add_child(root, a).unwrap();
        tree.set_children(root, &[b, a]).unwrap();
        tree.set_style(
            root,
            Style {
                flex_direction: FlexDirection::Column,
                ..Style::default()
            },
        )
        .unwrap();

        tree.compute_layout(root, AvailableSpace::MaxContent, AvailableSpace::MaxContent)
            .unwrap();

        let lb = tree.layout(b).unwrap();
        let la = tree.layout(a).unwrap();
        assert_eq!((lb.x, lb.y, lb.width), (0.0, 0.0, 30.0));
        assert_eq!((la.x, la.y, la.width), (0.0, 20.0, 20.0));
    }
}
