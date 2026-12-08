import {
  BarElement,
  CategoryScale,
  Chart as ChartJS,
  Filler,
  Legend,
  LinearScale,
  LineElement,
  PointElement,
  Tooltip,
} from "chart.js";

ChartJS.register(BarElement, CategoryScale, LinearScale, LineElement, PointElement, Tooltip, Legend, Filler);
ChartJS.defaults.color = "#a09b8c";
ChartJS.defaults.borderColor = "rgba(160,155,140,0.15)";
ChartJS.defaults.font.family = "Inter, system-ui, sans-serif";
