import { useId } from "react";
import { Card } from "./Card.js";
import type { JobView } from "./JobsSource.js";
import { Progress } from "./Progress.js";

const stateLabels = {
  queued: "Queued",
  running: "Running",
  done: "Done",
  failed: "Failed",
  canceled: "Canceled",
} as const;

export interface JobCardProps {
  job: JobView;
  className?: string;
}

/** A job's state, status and progress, from a queue view or app data. */
export function JobCard({ job, className = "" }: JobCardProps) {
  const title = useId();
  return (
    <Card
      role="group"
      aria-labelledby={title}
      title={<span id={title}>{job.title}</span>}
      description={job.source}
      className={className}
    >
      <div role="status">
        {stateLabels[job.state]}
        {job.status && <div>{job.status}</div>}
        {job.error && <div>{job.error}</div>}
      </div>
      {job.state === "running" && (
        <Progress label={`${job.title} progress`} value={job.fraction < 0 ? null : job.fraction * 100} />
      )}
    </Card>
  );
}
