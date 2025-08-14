# LLM Prompt: Create a Tactical Command Interface Frontend

## Task Overview
Create a sophisticated, military-themed tactical command interface frontend that resembles a professional security operations dashboard. The interface should convey authority, technical capability, and provide excellent user experience across all devices.

## Technical Requirements

### Technology Stack
- **Framework**: Next.js 15+ with React 19
- **Styling**: Tailwind CSS with custom color system
- **Icons**: Lucide React for consistent iconography
- **Components**: Shadcn/ui component library
- **TypeScript**: Full TypeScript implementation
- **Responsive**: Mobile-first responsive design

### Project Structure
```
app/
├── layout.tsx (root layout with theme provider)
├── page.tsx (main dashboard)
├── globals.css (global styles and CSS variables)
├── command-center/page.tsx
├── agent-network/page.tsx
├── operations/page.tsx
├── intelligence/page.tsx
└── systems/page.tsx
components/
├── ui/ (shadcn/ui components)
└── theme-provider.tsx
```

## Design Specifications

### Color Scheme
**Primary Colors:**
- Background: Pure black (#000000) - `bg-black`
- Sidebar: Very dark gray (#171717) - `bg-neutral-900`
- Cards: Dark gray (#171717) - `bg-neutral-900`
- Borders: Medium gray (#404040) - `border-neutral-700`

**Accent Colors:**
- Orange: (#f97316) - `text-orange-500` for brand, active states, highlights
- Status Indicators:
  - White (#ffffff) - Active/online
  - Gray (#6b7280) - Standby/inactive
  - Red (#ef4444) - Error/compromised

**Text Colors:**
- Primary: White (#ffffff) - `text-white`
- Secondary: Light gray (#9ca3af) - `text-neutral-400`
- Muted: Medium gray (#6b7280) - `text-neutral-500`
- Accent: Orange (#f97316) - `text-orange-500`

### Typography
- **Brand Title**: Bold, large text with wide letter spacing (`font-bold text-lg tracking-wider`)
- **Section Headers**: Medium weight, small text with wide tracking (`text-sm font-medium text-neutral-300 tracking-wider`)
- **Data Values**: Large, bold monospace (`text-2xl font-bold text-white font-mono`)
- **Labels**: Small, muted text (`text-xs text-neutral-500`)
- **Technical Data**: Monospace font (`font-mono`)

### Layout System
**Grid Layout:**
- Use 12-column grid system: `grid grid-cols-1 lg:grid-cols-12 gap-6`
- Mobile: Single column (`grid-cols-1`)
- Desktop: 12-column grid with responsive breakpoints
- Card sizing: `lg:col-span-4` (1/3 width) and `lg:col-span-8` (2/3 width)

**Spacing:**
- Card padding: `p-6`
- Card spacing: `space-y-6`
- Internal spacing: `space-y-2` to `space-y-4`
- Consistent gaps: `gap-6` for main grid, `gap-4` for internal elements

### Sidebar Design
**Features:**
- Collapsible sidebar (width: `w-70` to `w-16`)
- Smooth transitions: `transition-all duration-300`
- Fixed positioning on mobile: `fixed md:relative`
- Z-index management: `z-50` for proper layering
- Mobile overlay with `bg-black/50`

**Navigation:**
- Active state: `bg-orange-500 text-white`
- Inactive state: `text-neutral-400 hover:text-white hover:bg-neutral-800`
- Icons with labels (hidden when collapsed)
- System status indicator at bottom

## Component Requirements

### Main Dashboard (`page.tsx`)
**Structure:**
- Full-height layout: `h-screen`
- Flexbox layout with sidebar and main content
- Top toolbar with breadcrumbs and action buttons
- Content area with conditional rendering based on active section

**State Management:**
- `activeSection` state for navigation
- `sidebarCollapsed` state for sidebar toggle
- Responsive behavior for mobile devices

### Card Components
**Standard Card Pattern:**
```tsx
<Card className="bg-neutral-900 border-neutral-700">
  <CardHeader className="pb-3">
    <CardTitle className="text-sm font-medium text-neutral-300 tracking-wider">
      SECTION TITLE
    </CardTitle>
  </CardHeader>
  <CardContent>
    {/* Card content */}
  </CardContent>
</Card>
```

**Card Types to Implement:**
1. **Agent Allocation Card** - Grid layout with status indicators
2. **Activity Log Card** - Scrollable list with timestamps
3. **Encrypted Chat Card** - Visual elements with technical data
4. **Mission Chart Card** - SVG-based chart with grid overlay
5. **Mission Info Card** - Statistics with color-coded indicators

### Interactive Elements
**Hover States:**
- Navigation: `hover:text-white hover:bg-neutral-800`
- Cards: `hover:bg-neutral-700`
- Buttons: `hover:text-orange-500`

**Transitions:**
- All interactions: `transition-colors`
- Sidebar: `transition-all duration-300`
- Transforms: `transition-transform`

**Active States:**
- Selected navigation: `bg-orange-500 text-white`
- Status indicators: Color-coded dots with different states

## Visual Effects & Animations

### Animations
- **Pulse**: `animate-pulse` for system status indicators
- **Smooth Transitions**: 300ms duration for all transitions
- **Hover Effects**: Subtle background color changes

### SVG Graphics
**Chart Implementation:**
- Grid background using CSS Grid with border elements
- SVG polyline elements for data visualization
- Orange stroke (`#f97316`) for primary data
- White dashed stroke for secondary data
- Absolute positioning for axis labels

**Visual Elements:**
- Wireframe sphere with layered borders
- Grid overlays with opacity variations
- Technical diagrams with monospace text

## Data Visualization

### Chart Components
**Mission Activity Chart:**
- 8x6 grid overlay with `opacity-20`
- SVG polyline for data lines
- Y-axis labels: 200, 300, 400, 500
- X-axis labels: Date ranges
- Responsive scaling with container

**Status Indicators:**
- Color-coded dots for different states
- Animated elements for active systems
- Real-time timestamp displays

### Data Display
**Metrics:**
- Large, bold numbers in monospace font
- Consistent labeling and categorization
- Color-coded success/failure indicators
- Hierarchical information organization

## Responsive Design

### Mobile-First Approach
- Sidebar automatically collapses on mobile
- Single-column layout on small screens
- Touch-friendly spacing and interactions
- Mobile overlay for sidebar access

### Breakpoint Strategy
- **Mobile**: `grid-cols-1` - Single column
- **Large**: `lg:grid-cols-12` - 12-column grid
- **Responsive**: Smooth transitions between breakpoints

## Implementation Details

### CSS Variables
**Global CSS (`globals.css`):**
```css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  :root {
    --background: 0 0% 100%;
    --foreground: 0 0% 3.9%;
    /* ... other light theme variables */
  }
  .dark {
    --background: 0 0% 3.9%;
    --foreground: 0 0% 98%;
    /* ... other dark theme variables */
  }
}
```

### Tailwind Configuration
**Custom Colors (`tailwind.config.ts`):**
```typescript
colors: {
  background: 'hsl(var(--background))',
  foreground: 'hsl(var(--foreground))',
  // ... extend with custom color system
}
```

### Component Props
**Button Components:**
- Ghost variant: `variant="ghost"`
- Icon size: `size="icon"`
- Consistent hover states with orange accent

**Card Components:**
- Consistent background: `bg-neutral-900`
- Consistent borders: `border-neutral-700`
- Standard padding: `p-6`

## Content Requirements

### Sample Data
**Agent Information:**
- Agent IDs: G-078W, G-079X, G-080Y, G-081Z
- Code Names: VENGEFUL SPIRIT, OBSIDIAN SENTINEL, etc.
- Status indicators: active, standby, compromised

**Activity Log:**
- Timestamps in DD/MM/YYYY HH:MM format
- Agent actions with locations
- Technical terminology and military language

**Mission Data:**
- Risk levels: High, Medium, Low
- Success/failure statistics
- Real-time updates and timestamps

### Branding Elements
- **Title**: "TACTICAL OPS" in orange
- **Version**: "v2.1.7 CLASSIFIED"
- **Theme**: Military, security, professional
- **Language**: Technical, authoritative, precise

## Quality Standards

### Code Quality
- Full TypeScript implementation
- Consistent naming conventions
- Proper component separation
- Reusable utility functions

### Performance
- Optimized rendering with React best practices
- Efficient state management
- Smooth animations and transitions
- Responsive image handling

### Accessibility
- High contrast color combinations
- Clear visual hierarchy
- Keyboard navigation support
- Screen reader compatibility

## Deliverables

1. **Complete Next.js application** with all specified pages
2. **Responsive design** that works on all device sizes
3. **Consistent styling** using the specified color scheme
4. **Interactive elements** with proper hover states and transitions
5. **Data visualization** components with charts and status indicators
6. **Professional appearance** that conveys authority and capability
7. **Clean, organized code** with proper TypeScript types
8. **Mobile-first approach** with excellent mobile experience

## Success Criteria

The interface should:
- Look professional and authoritative
- Be fully responsive across all devices
- Have consistent styling and spacing
- Include smooth animations and transitions
- Display data in an organized, readable manner
- Convey a military/security aesthetic
- Provide excellent user experience
- Follow modern React and Next.js best practices

## Additional Notes

- Focus on creating a sophisticated, professional appearance
- Ensure all interactive elements have proper feedback
- Maintain consistency in spacing, colors, and typography
- Use the orange accent color strategically for highlights
- Implement proper loading states and animations
- Create a sense of real-time data and system monitoring
- Ensure the interface feels like a legitimate command center

This prompt should provide an LLM with all the technical details and design requirements needed to recreate a professional tactical command interface from scratch.