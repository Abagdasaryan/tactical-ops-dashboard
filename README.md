# Tactical OPS - Command Interface

A sophisticated, military-themed tactical command interface built with **Go** and **HTMX**, designed to resemble a professional security operations dashboard. This application provides the same functionality and design aesthetic as the original Next.js version, but implemented using Go for the backend and HTMX for dynamic frontend interactions.

## 🚀 Features

- **Real-time Dashboard**: Live monitoring of tactical operations
- **Agent Network Management**: Track and manage operational agents
- **Mission Control**: Real-time mission execution and monitoring
- **Intelligence Gathering**: Threat assessment and analysis
- **System Monitoring**: Infrastructure and security status
- **Responsive Design**: Mobile-first approach with excellent mobile experience
- **WebSocket Integration**: Real-time updates and live data streaming
- **HTMX Integration**: Dynamic content updates without page refreshes

## 🛠️ Technology Stack

- **Backend**: Go 1.21+
- **Frontend**: HTMX + Tailwind CSS
- **Routing**: Gorilla Mux
- **WebSockets**: Gorilla WebSocket
- **Templating**: Go HTML Templates
- **Styling**: Tailwind CSS (CDN)

## 📁 Project Structure

```
dashboard/
├── main.go                 # Main Go server application
├── go.mod                  # Go module dependencies
├── templates/              # HTML templates
│   ├── layout.html         # Main layout template
│   ├── dashboard.html      # Dashboard page
│   ├── command-center.html # Command center page
│   ├── agent-network.html  # Agent network page
│   ├── operations.html     # Operations page
│   ├── intelligence.html   # Intelligence page
│   └── systems.html        # Systems page
├── static/                 # Static assets (CSS, JS)
└── README.md              # This file
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd dashboard
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Run the application**
   ```bash
   go run main.go
   ```

4. **Access the application**
   Open your browser and navigate to `http://localhost:8080`

## 🌐 Available Routes

- `/` - Main dashboard
- `/command-center` - Mission control and strategic overview
- `/agent-network` - Agent management and network topology
- `/operations` - Mission execution and operational logs
- `/intelligence` - Threat analysis and intelligence gathering
- `/systems` - Technical infrastructure and system monitoring

## 🔧 API Endpoints

- `GET /api/agents` - Get all agents
- `GET /api/activity` - Get activity logs
- `GET /api/mission` - Get mission data
- `GET /api/systems` - Get system status
- `POST /api/update-status` - Update system status
- `GET /ws` - WebSocket connection for real-time updates

## 🎨 Design Features

### Color Scheme
- **Background**: Pure black (#000000)
- **Sidebar**: Very dark gray (#171717)
- **Cards**: Dark gray (#171717)
- **Borders**: Medium gray (#404040)
- **Accent**: Orange (#f97316) for highlights and active states

### Typography
- **Brand Title**: Bold, large text with wide letter spacing
- **Section Headers**: Medium weight, small text with wide tracking
- **Data Values**: Large, bold monospace font
- **Labels**: Small, muted text
- **Technical Data**: Monospace font for consistency

### Layout System
- 12-column grid system for desktop
- Single column layout for mobile
- Responsive breakpoints with smooth transitions
- Consistent spacing and card sizing

## 📱 Responsive Design

- **Mobile-first approach**
- **Collapsible sidebar** on mobile devices
- **Touch-friendly interactions**
- **Optimized spacing** for all screen sizes
- **Smooth transitions** between breakpoints

## ⚡ HTMX Features

- **Dynamic content updates** without page refreshes
- **Real-time data streaming** via WebSockets
- **Interactive forms** and buttons
- **Live status updates** and notifications
- **Seamless navigation** between sections

## 🔒 Security Features

- **Encrypted communications** (AES-256)
- **Secure WebSocket connections**
- **Input validation** and sanitization
- **Access control** and authentication ready
- **Firewall and intrusion detection** simulation

## 🚀 Performance Features

- **Efficient Go backend** with minimal memory footprint
- **Optimized HTML templates** for fast rendering
- **WebSocket connections** for real-time updates
- **Responsive design** with smooth animations
- **Minimal JavaScript** for better performance

## 🧪 Testing

To test the application:

1. **Start the server**
   ```bash
   go run main.go
   ```

2. **Test different pages**
   - Navigate through all sections
   - Test mobile responsiveness
   - Verify WebSocket connections
   - Check HTMX interactions

3. **Monitor console output**
   - Check for any errors
   - Verify WebSocket connections
   - Monitor API requests

## 🔧 Customization

### Adding New Pages

1. **Create template file** in `templates/` directory
2. **Add route handler** in `main.go`
3. **Update navigation** in `layout.html`
4. **Add data structures** as needed

### Modifying Data

1. **Update data structures** in `main.go`
2. **Modify templates** to display new data
3. **Add API endpoints** for dynamic updates
4. **Update WebSocket data** if needed

### Styling Changes

1. **Modify Tailwind classes** in templates
2. **Update custom CSS** in `layout.html`
3. **Adjust color scheme** variables
4. **Modify responsive breakpoints**

## 🚨 Troubleshooting

### Common Issues

1. **Port already in use**
   - Change port in `main.go` line 108
   - Kill existing process using port 8080

2. **Template parsing errors**
   - Check template syntax
   - Verify template file paths
   - Ensure proper Go template syntax

3. **WebSocket connection issues**
   - Check browser console for errors
   - Verify WebSocket endpoint is accessible
   - Check firewall settings

4. **HTMX not working**
   - Verify HTMX script is loaded
   - Check browser console for errors
   - Ensure proper HTMX attributes

## 📈 Future Enhancements

- **Database integration** (PostgreSQL/MySQL)
- **User authentication** and role-based access
- **Real-time notifications** and alerts
- **Data export** functionality
- **Advanced analytics** and reporting
- **Mobile app** development
- **API documentation** with Swagger
- **Unit and integration tests**

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- **HTMX** for dynamic frontend interactions
- **Tailwind CSS** for beautiful, responsive styling
- **Gorilla** for excellent Go web libraries
- **Go team** for the amazing programming language

## 📞 Support

For support and questions:
- Create an issue in the repository
- Check the troubleshooting section
- Review the code comments and documentation

---

**TACTICAL OPS v2.1.7 CLASSIFIED** - Built with Go and HTMX for maximum performance and reliability.
